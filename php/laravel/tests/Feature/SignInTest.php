<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Password;
use Illuminate\Testing\TestResponse;
use Symfony\Component\HttpFoundation\Response;
use Tests\Browser;

use function Pest\Laravel\travel;

/** @return TestResponse<Response> */
function signIn(Browser $browser, string $email, string $password = 'password', bool $remember = false): TestResponse
{
    return $browser->json('POST', '/auth/session', ['email' => $email, 'password' => $password, 'remember' => $remember]);
}

it('gives the session another id, so one that somebody planted is worth nothing', function () {
    $user = somebody(Role::Customer);
    $victim = new Browser;
    $victim->json('GET', '/csrf-cookie');
    $planted = clone $victim;

    signIn($victim, $user->email)->assertOk();

    $victim->json('GET', '/auth/email/verify')->assertOk()->assertJsonPath('email', $user->email);
    $planted->json('GET', '/auth/email/verify')->assertUnauthorized();
});

it('gives it another id again after the code', function () {
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $victim = new Browser;
    signIn($victim, $user->email)->assertExactJson(['two_factor' => true]);
    $planted = clone $victim;

    $victim->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertOk();

    $victim->json('GET', '/auth/email/verify')->assertOk();
    $planted->json('GET', '/auth/email/verify')->assertUnauthorized();
    $planted->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertUnauthorized();
});

it('says the same of an address without an account as of a wrong password', function () {
    $user = somebody(Role::Customer);
    $suspended = User::factory()->create(['suspended_at' => now()]);
    $answers = array_map(
        fn (string $email) => signIn(new Browser, $email, 'nope')->assertUnprocessable()->getContent(),
        [$user->email, $suspended->email, 'nobody@example.com'],
    );

    expect(array_unique($answers))->toHaveCount(1);
});

it('counts guesses for an address however it is written', function () {
    somebody(Role::Customer)->forceFill(['email' => 'kim@example.com'])->save();
    foreach (['kim@example.com', 'KIM@example.com', ' Kim@Example.com '] as $email) {
        signIn(new Browser, $email, 'nope')->assertUnprocessable();
    }

    // Not even with the right password, or the answer would tell which guess was right.
    signIn(new Browser, 'kım@example.com')->assertTooManyRequests();
    signIn(new Browser, 'kIm@example.com')->assertTooManyRequests()->assertHeader('X-RateLimit-Limit', '3')->assertHeader('X-RateLimit-Remaining', '0');
    // The page counts with it.
    (new Browser)->post('/login', ['email' => 'kim@example.com', 'password' => 'password'])->assertRedirect('/login')->assertSessionHasErrors('email');
    travel(1)->minutes();
    signIn(new Browser, 'kim@example.com')->assertOk();
});

it('takes the whole network of somebody with IPv6 for one guest', function () {
    $user = somebody(Role::Customer);
    foreach (range(1, 4) as $i) {
        $response = (new Browser)->send('POST', '/auth/session', content: json_encode(['email' => $user->email, 'password' => 'nope'], JSON_THROW_ON_ERROR), server: [
            'HTTP_ACCEPT' => 'application/json', 'CONTENT_TYPE' => 'application/json', 'REMOTE_ADDR' => "2001:db8::{$i}",
        ]);
    }

    $response->assertTooManyRequests();
});

it('does not let one guest try a password on every address', function () {
    foreach (range(1, 30) as $i) {
        signIn(new Browser, "somebody{$i}@example.com", 'nope')->assertUnprocessable();
    }

    signIn(new Browser, 'one-more@example.com', 'nope')->assertTooManyRequests();
});

it('takes nothing but text for an address and a password', function (mixed $email, mixed $password) {
    (new Browser)->json('POST', '/auth/session', ['email' => $email, 'password' => $password])->assertUnprocessable();
})->with([[['a@example.com'], 'password'], ['kim@example.com', ['password']], ['kim@example.com', true], [0, 0], [null, null]]);

it('ends every session, and every cookie that remembers, when the password changes', function (string $how) {
    $user = somebody(Role::Customer);
    $thief = Browser::of($user);
    $remembered = new Browser;
    signIn($remembered, $user->email, remember: true)->assertOk();
    $remembered->cookies = array_filter($remembered->cookies, fn (string $name) => str_starts_with($name, 'remember_'), ARRAY_FILTER_USE_KEY);
    expect($remembered->cookies)->toHaveCount(1);
    (clone $remembered)->json('GET', '/auth/email/verify')->assertOk();

    if ($how === 'account') {
        $user->forceFill(['role' => Role::Agent])->save();
        $owner = Browser::of($user);
        $owner->json('PUT', '/api/profile/password', ['current_password' => 'password', 'password' => 'correct-horse-9', 'password_confirmation' => 'correct-horse-9'])->assertNoContent();
        // The one that changed it goes on.
        $owner->json('GET', '/auth/email/verify')->assertOk();
    } else {
        $password = ['password' => 'Correct-Horse-9', 'password_confirmation' => 'Correct-Horse-9'];
        (new Browser)->json('POST', '/passwords/reset', ['token' => Password::createToken($user), 'email' => $user->email, ...$password])->assertNoContent();
    }

    $thief->json('GET', '/auth/email/verify')->assertUnauthorized();
    $remembered->json('GET', '/auth/email/verify')->assertUnauthorized();
})->with(['account', 'reset']);

it('shuts somebody out who is suspended while they are signed in', function () {
    $user = somebody(Role::Customer);
    $browser = Browser::of($user, confirmed: true);
    $user->forceFill(['suspended_at' => now()])->save();

    foreach ([['GET', '/auth/email/verify'], ['POST', '/auth/confirm-password'], ['POST', '/auth/two-factor'], ['GET', '/api/v2/card'], ['GET', '/account']] as [$method, $path]) {
        $browser->json($method, $path)->assertForbidden();
    }
    $browser->get('/login')->assertOk();
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
});

it('does not let a suspended account in, also not with a code', function () {
    $user = User::factory()->withSecondFactor(recovery: ['one', 'two'])->create();
    $browser = new Browser;
    signIn($browser, $user->email)->assertOk();
    $user->forceFill(['suspended_at' => now()])->save();

    $browser->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertForbidden();
    signIn($browser, $user->email)->assertForbidden();
    $browser->post('/login', ['email' => $user->email, 'password' => 'password'])->assertForbidden();
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
});

it('does not ask the next person in a browser for less', function () {
    $first = somebody(Role::Customer);
    $second = somebody(Role::Customer);
    $browser = Browser::of($first, confirmed: true);
    $browser->json('GET', '/api/v2/card')->assertOk()->assertJsonPath('number', "C-{$first->id}");

    signIn($browser, $second->email)->assertOk();

    $browser->json('GET', '/api/v2/card')->assertStatus(423);
});

it('forgets a login that waits for a code when somebody else signs in', function () {
    $careful = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $browser = new Browser;
    signIn($browser, $careful->email)->assertExactJson(['two_factor' => true]);
    signIn($browser, somebody(Role::Customer)->email)->assertOk();

    $browser->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertUnauthorized();
});

it('is not signed in while it waits for a code', function () {
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $browser = new Browser;
    signIn($browser, $user->email, remember: true)->assertExactJson(['two_factor' => true]);

    expect(array_filter(array_keys($browser->cookies), fn (string $name) => str_starts_with($name, 'remember_')))->toBe([]);
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
    $browser->get('/account')->assertRedirect('/login');
    $browser->json('GET', '/api/v2/tokens/current')->assertUnauthorized();
});

it('stops waiting for a code', function (Closure $meanwhile) {
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $browser = new Browser;
    signIn($browser, $user->email)->assertExactJson(['two_factor' => true]);
    $meanwhile($user);

    $browser->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertUnauthorized();
})->with([
    'after ten minutes' => [fn () => travel(10)->minutes()],
    'when the password changes' => [fn (User $user) => $user->forceFill(['password' => 'another'])->save()],
    'when the second factor is turned off' => [fn (User $user) => $user->forceFill(['two_factor' => null])->save()],
    'when the account is gone' => [fn (User $user) => $user->delete()],
]);

it('does not sign in when the password changes at the same moment', function () {
    $user = somebody(Role::Customer);
    User::retrieved(fn () => DB::table('users')->where('id', $user->id)->update(['password' => 'changed']));

    $browser = new Browser;
    signIn($browser, $user->email)->assertConflict();
    User::flushEventListeners();
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
});

it('remembers somebody, but asks for the password before something that matters', function () {
    $browser = new Browser;
    signIn($browser, somebody(Role::Customer)->email, remember: true)->assertOk();
    $browser->json('POST', '/auth/confirm-password', ['password' => 'password'])->assertNoContent();
    unset($browser->cookies['helpdesk_session']);

    $browser->json('GET', '/auth/email/verify')->assertOk();
    $browser->json('GET', '/api/v2/card')->assertStatus(423);
});

it('is over after signing out, also with the old cookies', function () {
    $browser = new Browser;
    signIn($browser, somebody(Role::Customer)->email, remember: true)->assertOk();
    $copy = clone $browser;
    $browser->json('DELETE', '/auth/session')->assertNoContent();

    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
    $copy->json('GET', '/auth/email/verify')->assertUnauthorized();
});

it('goes on to a page of ours and to no other', function () {
    $user = somebody(Role::Customer);
    $browser = new Browser;
    $browser->get('/login?intended=https://evil.example.org&url.intended=https://evil.example.org')->assertOk();
    $browser->post('/login', ['email' => $user->email, 'password' => 'password', 'intended' => 'https://evil.example.org'])->assertRedirect('http://localhost/account');

    $server = ['HTTP_ACCEPT' => 'text/html', 'HTTP_REFERER' => 'https://evil.example.org/'];
    (new Browser)->send('POST', '/login', ['email' => $user->email, 'password' => 'nope'], server: $server)->assertRedirect('http://localhost/login');
    (new Browser)->send('POST', '/login', [], server: $server)->assertRedirect('http://localhost/login');
    (new Browser)->send('POST', '/contact', [], server: $server)->assertRedirect('http://localhost/contact');
});

it('asks for a code on the page too', function () {
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $browser = new Browser;

    $browser->post('/login', ['email' => $user->email, 'password' => 'password'])->assertRedirect('/auth/two-factor-challenge');
    $browser->get('/account')->assertRedirect('/login');
});

it('does not put a password back in the form', function () {
    $browser = new Browser;
    $browser->post('/login', ['email' => '"><script>', 'password' => 'my-secret-guess']);

    $page = $browser->get('/login')->assertOk()->assertDontSee('my-secret-guess')->assertDontSee('"><script>', escape: false);
    $page->assertSee('must be a valid email address');
});
