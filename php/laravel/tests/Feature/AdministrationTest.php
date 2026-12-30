<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Rating;
use App\Models\Ticket;

use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

it('hides administration from everybody else', function (string $method, string $path) {
    json($method, $path, [], tokenOf(somebody(Role::Supervisor), '*'))->assertNotFound()->assertExactJson(['message' => 'Not Found']);
    json($method, $path, [], tokenOf(somebody(admin: true), 'tickets:read', 'account'))->assertForbidden();
})->with([
    ['GET', '/api/admin/users'], ['PUT', '/api/admin/users/1/role'], ['POST', '/api/admin/users/1/suspension'],
    ['GET', '/api/admin/reports/volume'], ['GET', '/api/admin/reports/workload'], ['GET', '/api/admin/reports/satisfaction'],
]);

it('takes only the role from the form of a role', function () {
    $user = somebody();
    $token = tokenOf(somebody(admin: true), 'admin');

    putJson("/api/admin/users/{$user->id}/role", ['role' => 'billing', 'email' => 'mine@example.com', 'suspended_at' => '2026-01-01'], $token)
        ->assertOk()->assertJson(['role' => 'billing', 'email' => $user->email, 'suspended_at' => null, 'admin' => false]);
    foreach (['customer', 'technician', ['agent'], ''] as $role) {
        putJson("/api/admin/users/{$user->id}/role", ['role' => $role], $token)->assertJsonValidationErrorFor('role');
    }
});

it('ends the tokens of somebody who is suspended', function () {
    $user = somebody();
    $theirs = tokenOf($user, '*');
    getJson('/api/profile', $theirs)->assertOk();

    postJson("/api/admin/users/{$user->id}/suspension", [], tokenOf(somebody(admin: true), 'admin'))->assertNoContent();

    app('auth')->forgetGuards();
    getJson('/api/profile', $theirs)->assertForbidden();
});

it('has nothing of a deleted ticket in a report', function () {
    $ticket = Ticket::factory()->for(somebody(), 'assignee')->create();
    $rating = new Rating;
    $rating->forceFill(['ticket_id' => $ticket->id, 'score' => 5])->save();
    $token = tokenOf(somebody(admin: true), 'admin');
    getJson('/api/admin/reports/satisfaction', $token)->assertOk();
    $ticket->delete();

    getJson('/api/admin/reports/satisfaction', $token)->assertNoContent();
    getJson('/api/admin/reports/volume?from=2020-01-01', $token)->assertJsonPath('data', []);
    expect(getJson('/api/admin/reports/workload', $token)->json('*.open'))->each->toBe(0);
});

it('answers a strange query without an error of its own', function (string $path) {
    expect(getJson($path, tokenOf(somebody(admin: true), 'admin'))->getStatusCode())->toBeLessThan(500, $path);
})->with([
    '/api/admin/users?filter[search][a][b]=c', '/api/admin/users?filter[admin]=perhaps', '/api/admin/users?filter[role][]=x',
    '/api/admin/users?include=tokens', '/api/admin/reports/volume?from[]=2026-01-01', '/api/admin/reports/volume?from=2026-01-01&until[]=a&by[]=status',
    '/api/admin/reports/volume?from=2026-01-01&by=password', '/api/admin/reports/volume?from=2026-01-01&until=2020-01-01',
]);

it('can include everything that it offers', function (string $path) {
    Ticket::factory()->create();
    $token = tokenOf(somebody(Role::Billing, admin: true), '*');
    $offered = getJson("{$path}?include=nothing", $token)->assertBadRequest()->json('allowed');
    assert(is_array($offered));

    expect($offered)->not->toBeEmpty();
    foreach ($offered as $include) {
        assert(is_string($include));
        getJson("{$path}?include={$include}", $token)->assertOk();
    }
})->with(['/api/customers', '/api/tickets', '/api/admin/users']);
