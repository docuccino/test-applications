<?php

declare(strict_types=1);

use App\Auth\PretendGoogle;
use App\Models\User;
use Illuminate\Support\Facades\Exceptions;
use Illuminate\Testing\TestResponse;
use Laravel\Socialite\Facades\Socialite;
use Laravel\Socialite\Two\User as Profile;
use Symfony\Component\HttpFoundation\Response;
use Tests\Browser;

/** Google as it really works, but it asks nothing: the state in the session is checked. */
function pretendGoogle(): void
{
    config()->set('services.google.client_id', 'helpdesk');
    Socialite::extend('google', fn () => Socialite::buildProvider(PretendGoogle::class, config()->array('services.google')));
}

/**
 * Socialite keeps the first request that it saw. Outside a test each request has a Socialite of its own.
 *
 * @return TestResponse<Response>
 */
function goBack(Browser $browser, string $path): TestResponse
{
    Socialite::forgetDrivers();

    return $browser->json('GET', $path);
}

/** @param array<string, mixed> $fields */
function googleSays(array $fields): void
{
    config()->set('services.google.client_id', 'helpdesk');
    $fields += ['sub' => '7', 'name' => 'Lee Marsh', 'email' => 'lee@example.com', 'email_verified' => true];
    Socialite::fake('google', (new Profile)->setRaw($fields)->map(['id' => $fields['sub'], 'name' => $fields['name'], 'email' => $fields['email']]));
}

function pathOf(?string $url): string
{
    return parse_url((string) $url, PHP_URL_PATH).'?'.parse_url((string) $url, PHP_URL_QUERY);
}

it('signs in only the browser that began', function () {
    pretendGoogle();
    $browser = new Browser;
    $back = pathOf(goBack($browser, '/auth/google/redirect')->assertRedirect()->headers->get('Location'));

    // Somebody else gets the link, and would be signed in to the account of whoever sent it.
    goBack(new Browser, $back)->assertForbidden()->assertJsonPath('message', 'This sign-in has ended. Try again.');
    goBack($browser, $back)->assertOk()->assertJsonPath('email', 'lee@example.com');
    $browser->json('GET', '/auth/email/verify')->assertOk();
    // It works once.
    goBack($browser, $back)->assertForbidden();
});

it('refuses to come back without what it began with', function (string $query) {
    Exceptions::fake();
    pretendGoogle();
    $browser = new Browser;
    goBack($browser, '/auth/google/redirect')->assertRedirect();

    goBack($browser, "/auth/google/callback{$query}")->assertForbidden();
    expect(User::query()->count())->toBe(0);
    Exceptions::assertNothingReported();
})->with(['', '?code=x', '?code=x&state=', '?code=x&state[]=', '?code[]=x&state=guess', '?error[]=x']);

it('never joins an account that has the same address', function () {
    $user = User::factory()->create(['email' => 'lee@example.com']);
    googleSays(['email' => 'Lee@Example.com']);

    $browser = new Browser;
    $browser->json('GET', '/auth/google/callback')->assertConflict();
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
    expect($user->refresh()->getAttributes())->toMatchArray(['provider' => null, 'provider_id' => null])->and(User::query()->count())->toBe(1);
});

it('signs nobody up whose address is not confirmed', function (mixed $verified) {
    googleSays(['email_verified' => $verified]);

    (new Browser)->json('GET', '/auth/google/callback')->assertForbidden();
    expect(User::query()->count())->toBe(0);
})->with([false, null, 'true', 1]);

it('knows somebody by the id of the provider, whatever their address is now', function () {
    googleSays([]);
    $id = (new Browser)->json('GET', '/auth/google/callback')->assertOk()->json('id');

    googleSays(['email' => 'new@example.com', 'email_verified' => false]);
    (new Browser)->json('GET', '/auth/google/callback')->assertOk()->assertJsonPath('id', $id)->assertJsonPath('email', 'lee@example.com');
    // Whoever has the old address now is somebody else.
    googleSays(['sub' => '8']);
    (new Browser)->json('GET', '/auth/google/callback')->assertConflict();
});

it('makes only a customer, and no session to stay', function () {
    googleSays(['role' => 'supervisor', 'is_admin' => true, 'name' => str_repeat('é', 300)]);
    (new Browser)->json('GET', '/auth/google/callback')->assertOk()->assertJsonPath('role', 'customer')->assertJsonPath('admin', false);
    expect(User::query()->sole()->remember_token)->toBeNull();
});

it('asks for the second factor, and refuses who is suspended', function () {
    googleSays([]);
    $user = User::factory()->withSecondFactor(recovery: ['one'])->create();
    $user->forceFill(['provider' => 'google', 'provider_id' => '7'])->save();

    $browser = new Browser;
    $browser->json('GET', '/auth/google/callback')->assertExactJson(['two_factor' => true]);
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
    $browser->json('POST', '/auth/two-factor-challenge', ['code' => 'one'])->assertOk()->assertJsonPath('id', $user->id);

    $user->forceFill(['suspended_at' => now()])->save();
    (new Browser)->json('GET', '/auth/google/callback')->assertForbidden();
});

it('pretends to be Google nowhere but on your own machine', function () {
    (new Browser)->json('GET', '/auth/google/redirect')->assertNotFound();
    (new Browser)->json('GET', '/auth/google/callback')->assertNotFound();
});
