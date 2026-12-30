<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Customer;
use App\Models\Invoice;
use App\Models\Tag;
use App\Models\Team;
use App\Models\Ticket;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

/**
 * @return array<array-key, mixed>
 */
function aCustomer(mixed ...$fields): array
{
    return [
        'name' => 'New Nursery', 'email' => 'new@example.com', 'plan' => 'free',
        'address' => ['line1' => '2 High Street', 'city' => 'Riverton', 'postal_code' => '9876 ZX', 'country' => 'NL'],
        ...$fields,
    ];
}

it('has no tickets or invoices in a customer that the token may not read', function () {
    $customer = Customer::factory()->has(Ticket::factory())->has(Invoice::factory())->create();
    $narrow = tokenOf(somebody(Role::Billing), 'customers:read');

    getJson("/api/customers/{$customer->id}", $narrow)->assertOk()->assertJsonMissingPath('data.latest_ticket');
    foreach (['tickets', 'latestTicket', 'invoices', 'largestInvoice', 'hasInvoices'] as $include) {
        getJson("/api/customers?include={$include}", $narrow)->assertBadRequest()->assertJsonPath('allowed', []);
    }
    // The scope alone is not enough, and neither is the role.
    getJson('/api/customers?include=invoices', tokenOf(somebody(), '*'))->assertBadRequest();
    getJson("/api/customers/{$customer->id}/statement?from=2026-01-01&until=2026-12-31", $narrow)->assertForbidden();
    getJson("/api/customers/{$customer->id}/statement?from=2026-01-01&until=2026-12-31", tokenOf(somebody(), '*'))->assertForbidden();
});

it('hides a deleted customer everywhere', function () {
    $customer = Customer::factory()->create(['name' => 'Secret Bakery']);
    $ticket = Ticket::factory()->for($customer)->create(['status' => TicketStatus::Closed]);
    $token = tokenOf(somebody(Role::Billing, admin: true), '*');
    deleteJson("/api/customers/{$customer->id}", [], $token)->assertNoContent();

    getJson("/api/customers/{$customer->id}", $token)->assertNotFound();
    getJson("/api/customers/{$customer->id}/statement", $token)->assertNotFound();
    putJson("/api/customers/{$customer->id}", aCustomer(), $token)->assertNotFound();
    deleteJson("/api/customers/{$customer->id}", [], $token)->assertNotFound();
    getJson('/api/customers', $token)->assertJsonPath('total', 0);
    getJson('/api/search?q=secret', $token)->assertJsonCount(0, 'customer');
    // An old ticket still says who asked.
    getJson("/api/tickets/{$ticket->id}", $token)->assertJsonPath('customer.name', 'Secret Bakery');
});

it('leaves no trace of the notes, and keeps them when a customer is sent back', function () {
    $token = tokenOf(somebody(), 'customers:read', 'customers:write');
    $id = postJson('/api/customers', aCustomer(notes: 'Never pays'), $token)->assertCreated()->json('data.id');
    assert(is_string($id));

    foreach ([getJson("/api/customers/{$id}", $token), getJson('/api/customers', $token), putJson("/api/customers/{$id}", aCustomer(), $token)] as $answer) {
        expect($answer->assertOk()->getContent())->not->toContain('Never pays', 'notes');
    }
    expect(Customer::query()->whereKey($id)->value('internal_notes'))->toBe('Never pays');
    putJson("/api/customers/{$id}", aCustomer(notes: null), $token)->assertOk();
    expect(Customer::query()->whereKey($id)->value('internal_notes'))->toBeNull();
});

it('takes no id or time from a form', function () {
    $answer = postJson('/api/customers', aCustomer(id: 'mine', deleted_at: '2020-01-01', created_at: '2020-01-01'), tokenOf(somebody(), 'customers:write'));

    expect($answer->assertCreated()->json('data.id'))->not->toBe('mine')
        ->and($answer->json('data.deleted_at'))->toBeNull()
        ->and($answer->json('data.created_at'))->not->toStartWith('2020');
});

it('refuses an amount or an address that makes no sense', function (array $fields, string $error) {
    postJson('/api/customers', aCustomer(...$fields), tokenOf(somebody(), 'customers:write'))->assertJsonValidationErrorFor($error);
})->with([
    [['credit_limit' => '-1'], 'credit_limit'], [['credit_limit' => 100000.01], 'credit_limit'], [['credit_limit' => 'NAN'], 'credit_limit'],
    [['credit_limit' => ['1']], 'credit_limit'], [['website' => 'javascript:alert(1)'], 'website'], [['email' => ['a@example.com']], 'email'],
    [['address' => 'here'], 'address'], [['address' => ['country' => ['NL']]], 'address.country'], [['phone' => "+31612345678\n1"], 'phone'],
]);

it('answers a strange query without an error of its own', function (string $path) {
    $customer = Customer::factory()->create();

    $answer = getJson(str_replace('{id}', $customer->id, $path), tokenOf(somebody(Role::Billing), '*'));

    expect($answer->getStatusCode())->toBeLessThan(500, $path);
})->with([
    '/api/customers?filter[name][a][b]=c', '/api/customers?filter[plan][]=x', '/api/customers?include[a]=tickets', '/api/customers?sort[]=name',
    '/api/customers/{id}/statement?from[]=a&until[]=b', '/api/customers/{id}/statement?from=2026-01-01&until=2026-12-31&status[]=paid',
    '/api/tags?fields=name', '/api/tags?fields[]=name', '/api/tags?fields[tags][]=name', '/api/tags?fields[tags][a][b]=name', '/api/tags?filter[name][]=x',
]);

it('lets only an administrator change teams, and delete tags', function (string $method, string $path, array $body) {
    $team = Team::factory()->create(['slug' => 'first-line']);
    $team->members()->attach(somebody());
    $tag = Tag::factory()->create();
    $path = str_replace('{tag}', (string) $tag->id, $path);

    json($method, $path, $body, tokenOf(somebody(Role::Supervisor), '*'))->assertForbidden();
    json($method, $path, $body, tokenOf(somebody(admin: true), 'teams:read', 'tickets:read'))->assertForbidden();
})->with([
    ['POST', '/api/teams', ['name' => 'Mine']], ['PATCH', '/api/teams/first-line', []], ['POST', '/api/teams/first-line/members', ['user_id' => 1, 'role' => 'lead']],
    ['DELETE', '/api/teams/first-line/members/1', []], ['PUT', '/api/teams/first-line/service-level', []], ['DELETE', '/api/tags/{tag}', []],
]);

it('gives every team an address of its own', function () {
    $token = tokenOf(somebody(admin: true), 'teams:write');
    postJson('/api/teams', ['name' => 'Night shift', 'slug' => 'mine', 'id' => 9], $token)->assertCreated()->assertJson(['data' => ['id' => 1, 'slug' => 'night-shift']]);

    foreach (['night-shift', 'NIGHT  shift', '!!!'] as $name) {
        postJson('/api/teams', ['name' => $name], $token)->assertJsonValidationErrorFor('name');
    }
    postJson('/api/teams', ['name' => 'Returns'], $token)->assertCreated();
    patchJson('/api/teams/returns', ['name' => 'Night Shift'], $token)->assertJsonValidationErrorFor('name');
    patchJson('/api/teams/returns', ['name' => 'Returns', 'slug' => 'other'], $token)->assertOk()->assertJsonPath('data.slug', 'returns');
});

it('puts no customer in a team', function () {
    Team::factory()->create(['slug' => 'first-line']);

    postJson('/api/teams/first-line/members', ['user_id' => somebody(Role::Customer)->id, 'role' => 'lead'], tokenOf(somebody(admin: true), '*'))
        ->assertJsonValidationErrorFor('user_id');
});

it('says nothing about a deleted ticket in what a team said', function () {
    $team = Team::factory()->create();
    $ticket = Ticket::factory()->for($team)->hasComments(1)->create();
    $token = tokenOf(somebody(), 'tickets:read');

    getJson("/api/teams/{$team->slug}/comments", $token)->assertJsonCount(1);
    $ticket->delete();
    getJson("/api/teams/{$team->slug}/comments", $token)->assertExactJson([]);
    getJson("/api/teams/{$team->slug}/comments", tokenOf(somebody(), 'teams:read'))->assertForbidden();
});

it('does not say how many tickets there are, to a token that may not read them', function () {
    $customer = Customer::factory()->has(Ticket::factory())->create();
    Team::factory()->create();

    getJson("/api/customers/{$customer->id}", tokenOf(somebody(), 'customers:read'))->assertOk()->assertJsonMissingPath('data.tickets_count');
    getJson('/api/teams', tokenOf(somebody(), 'teams:read'))->assertOk()->assertJsonPath('data.0.members_count', 0)->assertJsonMissingPath('data.0.tickets_count');
    app('auth')->forgetGuards();
    getJson("/api/customers/{$customer->id}", tokenOf(somebody(), 'customers:read', 'tickets:read'))->assertJsonPath('data.tickets_count', 1);
    app('auth')->forgetGuards();
    getJson('/api/teams', tokenOf(somebody(), 'teams:read', 'tickets:read'))->assertJsonPath('data.0.tickets_count', 0);
});
