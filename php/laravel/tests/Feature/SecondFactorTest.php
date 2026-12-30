<?php

declare(strict_types=1);

use App\Auth\SecondFactor;
use App\Enums\Role;
use App\Models\User;
use Illuminate\Support\Facades\DB;
use Illuminate\Validation\ValidationException;
use PragmaRX\Google2FA\Google2FA;
use Symfony\Component\HttpKernel\Exception\HttpException;
use Tests\Browser;

use function Pest\Laravel\freezeTime;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travel;

function codeOf(string $secret = 'JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP', int $steps = 0): string
{
    return (new Google2FA)->oathTotp($secret, intdiv(now()->getTimestamp(), 30) + $steps);
}

/** @return array<string, string> */
function deviceForm(User $user, ?string $code = null): array
{
    return ['email' => $user->email, 'password' => 'password', 'device_name' => 'phone', ...$code === null ? [] : ['code' => $code]];
}

it('makes the codes of RFC 6238', function (int $time, string $code) {
    expect((new Google2FA)->oathTotp('GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ', intdiv($time, 30)))->toBe($code);
})->with([[59, '287082'], [1111111109, '081804'], [1234567890, '005924'], [20000000000, '353130']]);

it('takes a code once, and no older one after it', function () {
    freezeTime();
    $user = User::factory()->withSecondFactor()->create();
    [$before, $now, $next] = [codeOf(steps: -1), codeOf(), codeOf(steps: 1)];

    postJson('/api/v2/tokens', deviceForm($user, $now))->assertCreated();
    postJson('/api/v2/tokens', deviceForm($user, $now))->assertJsonValidationErrorFor('code');
    postJson('/api/v2/tokens', deviceForm($user, $before))->assertJsonValidationErrorFor('code');
    postJson('/api/v2/tokens', deviceForm($user, $next))->assertCreated();
});

it('takes a code from a clock that is a little off, and no more than that', function () {
    freezeTime();
    foreach ([-2 => false, -1 => true, 1 => true, 2 => false] as $steps => $works) {
        $user = User::factory()->withSecondFactor()->create();
        postJson('/api/v2/tokens', deviceForm($user, codeOf(steps: $steps)))->assertStatus($works ? 201 : 422);
    }
});

it('takes a recovery code once', function () {
    $user = User::factory()->withSecondFactor(recovery: ['one', 'two'])->create();

    postJson('/api/v2/tokens', deviceForm($user, 'one'))->assertCreated();
    postJson('/api/v2/tokens', deviceForm($user, 'one'))->assertJsonValidationErrorFor('code');
    postJson('/api/v2/tokens', deviceForm($user, 'two'))->assertCreated();
});

it('lets one of two requests in that use a code at the same moment', function (bool $recovery) {
    freezeTime();
    $code = $recovery ? 'one' : codeOf();
    $id = User::factory()->withSecondFactor(recovery: ['one'])->create()->id;
    [$first, $second] = [User::query()->findOrFail($id), User::query()->findOrFail($id)];

    app(SecondFactor::class)->check($first, $code);
    expect(fn () => app(SecondFactor::class)->check($second, $code))->toThrow(HttpException::class, 'Your account changed a moment ago.');
})->with(['a code of an app' => [false], 'a recovery code' => [true]]);

it('counts wrong codes for the account, wherever they are tried', function () {
    freezeTime();
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $browser = new Browser;
    $browser->json('POST', '/auth/session', ['email' => $user->email, 'password' => 'password'])->assertOk();
    foreach (range(1, 2) as $i) {
        $browser->json('POST', '/auth/two-factor-challenge', ['code' => '000000'])->assertUnprocessable();
    }
    foreach (range(1, 3) as $i) {
        postJson('/api/v2/tokens', deviceForm($user, '000000'))->assertUnprocessable();
    }

    // Also the right code has to wait.
    $browser->json('POST', '/auth/two-factor-challenge', ['code' => codeOf()])->assertTooManyRequests()->assertHeader('Retry-After');
    postJson('/api/v2/tokens', deviceForm($user, 'one'))->assertTooManyRequests()->assertHeader('X-RateLimit-Limit', '5');
    travel(1)->minutes();
    $browser->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertOk();
});

it('takes nothing that only looks like a code', function (mixed $code) {
    freezeTime();
    $user = User::factory()->withSecondFactor()->create();
    postJson('/api/v2/tokens', [...deviceForm($user), 'code' => $code])->assertUnprocessable()->assertJsonMissingPath('token');
})->with([
    '٠٠٠٠٠٠', '12345', '1234567', [['000000']], 0, true, '000000%00', str_repeat('1', 41),
]);

it('has nothing to do with the tokens of the first version', function () {
    $user = User::factory()->withSecondFactor()->create();
    postJson('/api/tokens', ['email' => $user->email, 'password' => 'password', 'device' => 'phone'])->assertForbidden();
});

it('turns on only with a code from the same browser', function () {
    freezeTime();
    $user = somebody(Role::Customer);
    $browser = Browser::of($user, confirmed: true);
    $secret = $browser->json('POST', '/auth/two-factor')->assertCreated()->json('secret');
    $other = Browser::of($user, confirmed: true);

    $code = ['code' => codeOf(is_string($secret) ? $secret : '')];
    $other->json('POST', '/auth/two-factor/confirm', $code)->assertUnprocessable();
    expect($user->refresh()->two_factor)->toBeNull();
    $browser->json('POST', '/auth/two-factor/confirm', $code)->assertOk()->assertJsonCount(8, 'recovery_codes');

    // The code is used now, so nobody who saw it can sign in with it.
    postJson('/api/v2/tokens', deviceForm($user, $code['code']))->assertUnprocessable();
    $browser->json('POST', '/auth/two-factor')->assertConflict();
    $browser->json('POST', '/auth/two-factor/confirm', $code)->assertConflict();
});

it('keeps the secret and the codes where nobody can read them', function () {
    freezeTime();
    config()->set('session.driver', 'database');
    $user = somebody(Role::Customer);
    $browser = Browser::of($user, confirmed: true);
    $secret = $browser->json('POST', '/auth/two-factor')->json('secret');
    assert(is_string($secret));
    $sessions = DB::table('sessions')->pluck('payload')->map(fn (mixed $payload) => base64_decode(is_string($payload) ? $payload : ''))->implode('');
    expect($sessions)->not->toBe('');
    expect($sessions)->not->toContain($secret);

    $codes = $browser->json('POST', '/auth/two-factor/confirm', ['code' => codeOf($secret)])->assertOk()->json('recovery_codes');
    assert(is_array($codes) && is_string($codes[0]));
    $user->refresh();
    $kept = $user->getRawOriginal('two_factor');
    expect(is_string($kept) ? $kept : $secret)->not->toContain($secret);
    expect(json_encode($user->two_factor, JSON_THROW_ON_ERROR))->not->toContain($codes[0]);
    expect($user->toJson())->not->toContain('two_factor');
    postJson('/api/v2/tokens', deviceForm($user, $codes[0]))->assertCreated();
});

it('asks for the password again before it changes anything', function (string $method, string $path) {
    $user = User::factory()->withSecondFactor()->create();
    $browser = Browser::of(somebody(Role::Customer));

    $browser->json($method, $path)->assertStatus(423);
    expect($user->refresh()->two_factor)->not->toBeNull();
})->with([
    ['POST', '/auth/two-factor'], ['POST', '/auth/two-factor/confirm'], ['PUT', '/auth/two-factor/recovery-codes'], ['DELETE', '/auth/two-factor'],
]);

it('does not change a second factor that somebody else just changed', function (string $what) {
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create()->refresh();
    DB::table('users')->where('id', $user->id)->update(['password' => 'changed']);

    expect(fn () => $what === 'off' ? app(SecondFactor::class)->turnOff($user) : app(SecondFactor::class)->replaceRecoveryCodes($user))->toThrow(HttpException::class);
    expect($user->refresh()->two_factor)->not->toBeNull();
})->with(['off', 'codes']);

it('needs a second factor to have codes', function () {
    expect(fn () => app(SecondFactor::class)->check(somebody(), '123456'))->toThrow(ValidationException::class);
});

it('takes no lists where it expects text', function () {
    $browser = Browser::of(somebody(Role::Customer), confirmed: true);
    $browser->json('POST', '/auth/two-factor/confirm', ['code' => ['a']])->assertUnprocessable();
    $browser->json('POST', '/auth/two-factor-challenge', ['code' => ['a']])->assertUnprocessable();
    $browser->json('POST', '/auth/confirm-password', ['password' => ['a']])->assertUnprocessable();
});
