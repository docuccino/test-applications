<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Article;
use App\Models\Customer;
use App\Models\Team;
use App\Models\Ticket;
use App\Support\Csv;

use function Pest\Laravel\call;
use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

it('has only what the token may read in an answer', function () {
    $ticket = Ticket::factory()->for(Customer::factory()->create(['email' => 'secret@example.com']))->for(Team::factory())->create();
    $narrow = tokenOf(somebody(), 'tickets:read');

    getJson("/api/tickets/{$ticket->id}", $narrow)->assertOk()->assertJsonMissingPath('customer')->assertJsonMissingPath('team');
    getJson('/api/tickets?include=customer', $narrow)->assertBadRequest();
    getJson('/api/tickets?filter[plan]=premium', $narrow)->assertBadRequest();
    getJson("/api/tickets/{$ticket->id}", tokenOf(somebody(), 'tickets:read', 'customers:read', 'teams:read'))
        ->assertJsonPath('customer.email', 'secret@example.com')->assertJsonPath('team.id', $ticket->team_id);
});

it('finds only what the token may read', function () {
    Ticket::factory()->for(Customer::factory()->create(['name' => 'Secret Bakery']))->create(['subject' => 'A secret printer']);
    Article::factory()->create(['title' => 'A secret draft']);
    Article::factory()->published()->create(['title' => 'A secret for all']);

    getJson('/api/search?q=secret', tokenOf(somebody(), 'devices:read'))->assertForbidden();
    getJson('/api/search?q=secret', tokenOf(somebody(), 'tickets:read'))
        ->assertJsonMissingPath('customer')->assertJsonPath('ticket.0.title', 'A secret printer')
        ->assertJsonCount(1, 'article')->assertJsonPath('article.0.title', 'A secret for all');
    getJson('/api/search?q=secret&types[]=customer', tokenOf(somebody(), 'tickets:read'))->assertForbidden();
    getJson('/api/search?q=secret&types[]=customer', tokenOf(somebody(), '*'))->assertJsonPath('customer.0.title', 'Secret Bakery');
});

it('refuses to write with a token that reads', function (string $method, string $path) {
    $ticket = Ticket::factory()->create();

    json($method, str_replace('{id}', (string) $ticket->id, $path), [], tokenOf(somebody(Role::Supervisor, admin: true), 'tickets:read'))->assertForbidden();
})->with([
    ['POST', '/api/tickets'], ['POST', '/api/tickets/import'], ['POST', '/api/tickets/resolutions'], ['PATCH', '/api/tickets/{id}'],
    ['DELETE', '/api/tickets/{id}'], ['POST', '/api/tickets/{id}/restore'], ['PUT', '/api/tickets/{id}/assignee'],
    ['DELETE', '/api/tickets/{id}/assignee'], ['POST', '/api/tickets/{id}/transitions'], ['PUT', '/api/tickets/{id}/tags'],
]);

it('hides a deleted ticket everywhere', function () {
    $ticket = Ticket::factory()->create(['subject' => 'A secret printer']);
    $ticket->delete();
    $token = tokenOf(somebody(Role::Supervisor), '*');
    $path = "/api/tickets/{$ticket->id}";

    getJson($path, $token)->assertNotFound();
    getJson("/api/references/{$ticket->reference}", $token)->assertNotFound();
    patchJson($path, [], $token)->assertNotFound();
    deleteJson($path, [], $token)->assertNotFound();
    putJson("{$path}/assignee", ['user_id' => 1], $token)->assertNotFound();
    deleteJson("{$path}/assignee", [], $token)->assertNotFound();
    postJson("{$path}/transitions", ['status' => 'pending'], $token)->assertNotFound();
    putJson("{$path}/tags", ['tag_ids' => []], $token)->assertNotFound();
    postJson('/api/tickets/resolutions', ['ticket_ids' => [$ticket->id]], $token)->assertJsonPath('0.status', 404);
    getJson('/api/tickets', $token)->assertJsonPath('total', 0);
    getJson('/api/search?q=secret', $token)->assertJsonCount(0, 'ticket');
    expect(getJson('/api/tickets/export', $token)->streamedContent())->toBe('[]');
});

it('takes no reference, status or assignee from a form', function () {
    $ticket = [
        'customer_id' => Customer::factory()->create()->id, 'subject' => 'It broke', 'body' => 'Again.', 'priority' => 2, 'channel' => 'web',
        'id' => 99, 'reference' => 'HD-1', 'status' => 'closed', 'assignee_id' => somebody()->id, 'resolved_at' => '2020-01-01',
    ];

    postJson('/api/tickets', $ticket, tokenOf(somebody(), 'tickets:write'))
        ->assertCreated()->assertJson(['id' => 1, 'reference' => 'HD-000001', 'status' => 'open', 'assignee_id' => null, 'resolved_at' => null]);
});

it('gives no tickets to a customer', function () {
    $ticket = Ticket::factory()->create();

    putJson("/api/tickets/{$ticket->id}/assignee", ['user_id' => somebody(Role::Customer)->id], tokenOf(somebody(), 'tickets:write'))
        ->assertJsonValidationErrorFor('user_id');
});

it('imports all of the rows, or none', function () {
    $good = ['customer_email' => Customer::factory()->create()->email, 'subject' => 'Old one'];
    $token = tokenOf(somebody(), 'tickets:write');

    postJson('/api/tickets/import', [$good, [...$good, 'priority' => 99999]], $token)->assertJsonValidationErrorFor('1.priority');
    postJson('/api/tickets/import', array_fill(0, 101, $good), $token)->assertUnprocessable();
    postJson('/api/tickets/import', ['text', 5], $token)->assertUnprocessable();
    call('POST', '/api/tickets/import', server: ['CONTENT_TYPE' => 'application/json', 'HTTP_ACCEPT' => 'application/json', 'HTTP_AUTHORIZATION' => $token['Authorization']], content: '[{')
        ->assertBadRequest();
    expect(Ticket::query()->count())->toBe(0);

    postJson('/api/tickets/import', [$good, $good], $token)->assertAccepted()->assertJson(['imported' => 2, 'tickets' => ['HD-000001', 'HD-000002']]);
});

it('goes only where a ticket can go', function (TicketStatus $from, TicketStatus $to) {
    $ways = ['open pending', 'open resolved', 'open closed', 'pending open', 'pending resolved', 'resolved open', 'resolved closed'];

    expect($from->canBecome($to))->toBe(in_array("{$from->value} {$to->value}", $ways, true));
})->with(TicketStatus::cases(), TicketStatus::cases());

it('keeps a spreadsheet from running a cell', function (string $text, string $cell) {
    expect(Csv::cell($text))->toBe($cell);
})->with([['=1+1', "'=1+1"], ['+1', "'+1"], ['-1', "'-1"], ['@SUM(A1)', "'@SUM(A1)"], ["\t=1", "'\t=1"], ['a=1', 'a=1'], ['', '']]);

it('answers a strange query without an error of its own', function (string $query) {
    Ticket::factory()->create();
    $token = tokenOf(somebody(), '*');

    expect(getJson("/api/tickets?{$query}", $token)->getStatusCode())->toBeLessThan(500)
        ->and(getJson("/api/search?{$query}", $token)->getStatusCode())->toBeLessThan(500);
})->with([
    'filter[priority]=%3E', 'filter[priority][a][b]=1', 'filter[search][a][b]=c', 'filter[trashed][]=with', 'filter[overdue][]=true', 'filter[plan][a][b]=1',
    'filter[status]=', 'include[]=tags', 'include=tags,,tags', 'sort=-', 'page[a]=1', 'q[]=ab', 'q=ab&types[a][b]=ticket', 'q=ab&limit[]=1', 'q=%25%25&limit=-1',
]);

it('keeps whom to call back, and why a ticket was closed', function () {
    $user = somebody(Role::Supervisor);
    $token = tokenOf($user, 'tickets:write');
    $id = postJson('/api/tickets', [
        'customer_id' => Customer::factory()->create()->id, 'subject' => 'Call me back', 'body' => 'Please.', 'priority' => 4, 'channel' => 'phone',
        'contact' => ['name' => 'Kim', 'phone' => '+44 20 7946 0123'],
    ], $token)->assertCreated()->assertJsonPath('contact', ['name' => 'Kim', 'phone' => '+44 20 7946 0123', 'email' => null])->json('id');
    assert(is_int($id));

    postJson("/api/tickets/{$id}/transitions", ['status' => 'closed', 'reason' => 'It was a duplicate.'], $token)->assertAccepted();
    getJson("/api/tickets/{$id}", $token)->assertJsonPath('status_reason', 'It was a duplicate.');
});
