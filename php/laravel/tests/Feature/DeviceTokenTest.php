<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Support\Facades\DB;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travel;

it('makes a token that may do what was asked and no more', function () {
    $user = somebody(Role::Customer);
    $form = ['email' => $user->email, 'password' => 'password', 'device_name' => 'phone'];
    $bearer = function (array $more) use ($form): array {
        $token = postJson('/api/v2/tokens', [...$form, ...$more])->assertCreated()->json('token');
        app('auth')->forgetGuards();

        return ['Authorization' => 'Bearer '.(is_string($token) ? $token : '')];
    };

    getJson('/api/v2/community', $bearer([]))->assertForbidden();
    expect(postJson('/api/v2/tokens', $form)->json('scopes'))->toBe(['devices:read'])
        ->and(postJson('/api/v2/tokens', [...$form, 'scopes' => []])->json('scopes'))->toBe([])
        ->and(postJson('/api/v2/tokens', [...$form, 'scopes' => ['loans', 'account', 'loans']])->json('scopes'))->toBe(['account', 'loans']);
    getJson('/api/v2/community', $bearer(['scopes' => []]))->assertForbidden();
    getJson('/api/v2/community', $bearer(['scopes' => ['loans']]))->assertForbidden();
    foreach ([['*'], ['admin'], ['tickets:read'], [['account']], [''], 'account', ['a' => 'account']] as $scopes) {
        postJson('/api/v2/tokens', [...$form, 'scopes' => $scopes])->assertUnprocessable()->assertJsonMissingPath('token');
    }
});

it('revokes only the token that asks for it', function () {
    $user = somebody(Role::Customer);
    $kept = tokenOf($user, 'account');
    $lost = tokenOf($user, 'account');

    deleteJson('/api/v2/tokens/current', headers: $lost)->assertNoContent();
    app('auth')->forgetGuards();
    getJson('/api/v2/tokens/current', $lost)->assertUnauthorized();
    getJson('/api/v2/tokens/current', $kept)->assertOk()->assertJsonMissingPath('token');
});

it('ends after thirty days', function () {
    $user = somebody(Role::Customer);
    $token = postJson('/api/v2/tokens', ['email' => $user->email, 'password' => 'password', 'device_name' => 'phone'])->json('token');
    assert(is_string($token));
    $header = ['Authorization' => "Bearer {$token}"];

    travel(29)->days();
    getJson('/api/v2/tokens/current', $header)->assertOk();
    travel(2)->days();
    app('auth')->forgetGuards();
    getJson('/api/v2/tokens/current', $header)->assertUnauthorized();
});

it('gives no token for an account that changes at the same moment', function (string $column, string $value) {
    $user = somebody(Role::Customer);
    User::retrieved(fn () => DB::table('users')->where('id', $user->id)->update([$column => $value]));

    postJson('/api/v2/tokens', ['email' => $user->email, 'password' => 'password', 'device_name' => 'phone'])->assertConflict();
    expect($user->tokens()->count())->toBe(0);
})->with([['password', 'changed'], ['suspended_at', '2026-12-01 09:30:00'], ['two_factor', 'on now']]);

it('says no more of a suspended account than that, and only with the password', function () {
    $user = User::factory()->withSecondFactor()->create(['suspended_at' => now()]);
    $form = ['email' => $user->email, 'device_name' => 'phone'];

    postJson('/api/v2/tokens', [...$form, 'password' => 'password'])->assertForbidden();
    postJson('/api/v2/tokens', [...$form, 'password' => 'nope'])->assertUnprocessable();
});

it('counts the guesses at one password together, wherever they are made', function () {
    $user = somebody(Role::Customer);
    $ways = [
        ['/api/v2/tokens', ['device_name' => 'phone']],
        ['/api/tokens', ['device' => 'phone']],
        ['/auth/session', []],
    ];
    foreach ($ways as [$path, $more]) {
        postJson($path, ['email' => $user->email, 'password' => 'nope', ...$more])->assertUnprocessable();
    }
    foreach ($ways as [$path, $more]) {
        postJson($path, ['email' => $user->email, 'password' => 'password', ...$more])->assertTooManyRequests()->assertHeader('Retry-After');
    }

    travel(61)->seconds();
    postJson('/api/v2/tokens', ['email' => $user->email, 'password' => 'password', 'device_name' => 'phone'])->assertCreated();
});
