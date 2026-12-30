<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Credit;

use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travelTo;

beforeEach(function () {
    config(['helpdesk.integration_key' => 'integration-key']);
    travelTo('2026-12-01 09:30:00');
    Credit::factory()->create();
});

it('refuses a wrong key, and every key when there is none', function (?string $ours, mixed $given) {
    config(['helpdesk.integration_key' => $ours]);

    foreach (['1', '9'] as $id) {
        postJson("/api/terminals/{$id}/charges", [], ['X-Integration-Key' => $given])->assertForbidden()->assertExactJson(['error' => 'wrong_key']);
        getJson("/api/legacy/credits/{$id}/balance", ['X-Integration-Key' => $given])->assertForbidden()->assertExactJson(['error' => 'wrong_key']);
    }
})->with([['integration-key', 'wrong'], ['integration-key', 'integration-key2'], [null, 'a'], ['', '0']]);

it('does not take an account in place of the key', function () {
    postJson('/api/terminals/1/charges', ['amount' => 1, 'reference' => 'COUNTER-1'], tokenOf(somebody(Role::Billing, admin: true), '*'))->assertUnauthorized();
});

it('is open from eight to eight', function (string $time, int $status) {
    travelTo("2026-12-01 {$time}");

    postJson('/api/terminals/1/charges', ['amount' => 1, 'reference' => 'COUNTER-1'], ['X-Integration-Key' => 'integration-key'])->assertStatus($status);
})->with([['07:59:59', 503], ['08:00:00', 201], ['19:59:59', 201], ['20:00:00', 503]]);

it('tells the terminals no more of an error than others hear', function () {
    Credit::retrieved(fn () => throw new RuntimeException('secret'));

    getJson('/api/legacy/credits/1/balance', ['X-Integration-Key' => 'integration-key'])
        ->assertOk()->assertExactJson(['ok' => false, 'code' => 500, 'error' => 'Server Error']);
    getJson('/api/legacy/credits/9/balance', ['X-Integration-Key' => 'integration-key'])->assertJson(['code' => 404, 'error' => 'Not Found']);
});

it('hides the error of a currency without rates', function () {
    expect(getJson('/api/rates/xts')->assertServerError()->getContent())->not->toContain('array', 'RateController');
});
