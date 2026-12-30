<?php

declare(strict_types=1);

use App\Billing\ChargeCredit;
use App\Billing\InsufficientFunds;
use App\Enums\Role;
use App\Models\Credit;
use App\Models\CreditCharge;
use Illuminate\Support\Facades\DB;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\postJson;

it('shows credits to nobody else, and does not say which there are', function (string $method, string $path) {
    Credit::factory()->create();
    foreach (['1', '9'] as $id) {
        json($method, str_replace('{id}', $id, $path), [], tokenOf(somebody(Role::Supervisor), '*'))->assertForbidden();
        json($method, str_replace('{id}', $id, $path), [], tokenOf(somebody(Role::Billing), 'tickets:write'))->assertForbidden();
    }
})->with([
    ['POST', '/api/credits'], ['GET', '/api/credits/{id}'], ['DELETE', '/api/credits/{id}'],
    ['POST', '/api/credits/{id}/charges'], ['GET', '/api/credits/{id}/statements/2026-10'],
]);

it('needs the right to write to take money', function () {
    Credit::factory()->create();

    postJson('/api/credits/1/charges', ['amount' => 1, 'reference' => 'INV-1'], tokenOf(somebody(Role::Billing), 'billing:read'))->assertForbidden();
});

it('says nothing about a partner or the reason that a credit is frozen', function () {
    $credit = Credit::factory()->create();
    $credit->forceFill(['partner' => 'riverside', 'frozen_by' => 'HD-000012'])->save();

    expect(getJson('/api/credits/1', tokenOf(somebody(Role::Billing), 'billing:read'))->assertOk()->getContent())->not->toContain('riverside', 'HD-000012');
});

it('takes no partner from a form', function () {
    postJson('/api/credits', ['holder' => 'Sam Hill', 'expires_on' => today()->addDay()->toDateString(), 'partner' => 'riverside', 'id' => 9], tokenOf(somebody(Role::Billing), '*'))
        ->assertCreated()->assertJson(['id' => 1]);
    expect(Credit::query()->value('partner'))->toBeNull();
});

it('refuses an amount or a reference that makes no sense', function (array $fields, string $error) {
    Credit::factory()->create();

    postJson('/api/credits/1/charges', $fields + ['amount' => 1, 'reference' => 'INV-1'], tokenOf(somebody(Role::Billing), '*'))
        ->assertUnprocessable()->assertJsonPath('invalid_params.0.name', $error);
    expect(Credit::query()->value('balance'))->toBe(5000);
})->with([
    [['amount' => -5], 'amount'], [['amount' => 1.5], 'amount'], [['amount' => [1]], 'amount'], [['amount' => 1e30], 'amount'],
    [['reference' => ['INV-1']], 'reference'], [['reference' => "INV-1\n1"], 'reference'],
]);

// Both looked at the balance before either took from it.
it('cannot be spent twice at once', function () {
    $credit = Credit::factory()->create();
    $late = Credit::query()->findOrFail($credit->id);
    app(ChargeCredit::class)($credit, 4000, 'INV-1');

    expect(fn () => app(ChargeCredit::class)($late, 4000, 'INV-2'))->toThrow(InsufficientFunds::class, 'The credit holds 1000 cents');
    expect(CreditCharge::query()->count())->toBe(1);
});

it('is not deleted when money came in the meantime', function () {
    Credit::factory()->create(['balance' => 0]);
    Credit::retrieved(fn () => DB::table('credits')->update(['balance' => 100]));

    deleteJson('/api/credits/1', [], tokenOf(somebody(Role::Billing), '*'))->assertConflict();
});
