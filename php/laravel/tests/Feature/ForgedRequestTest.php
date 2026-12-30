<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Http\Middleware\RequireActive;
use App\Models\User;
use Illuminate\Contracts\Encryption\Encrypter;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Foundation\Http\Middleware\PreventRequestForgery;
use Illuminate\Routing\Route;
use Illuminate\Support\Facades\Route as Router;
use Tests\Browser;

// Laravel lets every request of a test past this check.
beforeEach(fn () => app()->bind(PreventRequestForgery::class, fn (Application $app) => new class($app, $app->make(Encrypter::class)) extends PreventRequestForgery
{
    protected function runningUnitTests(): bool
    {
        return false;
    }
}));

it('does nothing for a page of another site', function (string $method, string $path) {
    $user = somebody(Role::Technician);
    $browser = Browser::of($user, confirmed: true);
    $forged = ['HTTP_ACCEPT' => 'application/json', 'HTTP_ORIGIN' => 'https://evil.example.org', 'HTTP_REFERER' => 'https://evil.example.org/'];
    foreach (['cross-site', 'same-site', 'none'] as $site) {
        $browser->send($method, $path, server: [...$forged, 'HTTP_SEC_FETCH_SITE' => $site])->assertStatus(419);
    }
    // An old browser says nothing of the site.
    $browser->send($method, $path, server: [...$forged, 'HTTP_SEC_FETCH_SITE' => ''])->assertStatus(419);
})->with(fn () => [
    ['DELETE', '/auth/session'], ['POST', '/auth/session'], ['POST', '/auth/confirm-password'], ['POST', '/auth/two-factor-challenge'], ['DELETE', '/auth/two-factor'],
    ['POST', '/auth/two-factor'], ['PUT', '/auth/two-factor/recovery-codes'], ['POST', '/auth/email/verification-notification'], ['POST', '/passwords/reset'],
    ['POST', '/passwords/links'], ['POST', '/login'], ['POST', '/contact'],
]);

it('takes a session for the API only from a page of ours', function () {
    $user = somebody();
    $browser = Browser::of($user);
    $browser->json('GET', '/api/profile')->assertOk()->assertJsonPath('email', $user->email);

    $browser->json('GET', '/api/profile', headers: ['Referer' => 'https://evil.example.org/', 'Sec-Fetch-Site' => 'cross-site'])->assertUnauthorized();
    // The Referer may be missing or wrong, and the check has to hold by itself.
    $browser->json('PATCH', '/api/profile', ['name' => 'Evil'], ['Referer' => 'http://localhost/', 'Sec-Fetch-Site' => 'cross-site'])->assertStatus(419);
    $browser->json('PATCH', '/api/profile', ['name' => 'Evil'], ['Referer' => 'https://localhost.evil.example.org/'])->assertUnauthorized();
    expect(User::query()->where('name', 'Evil')->exists())->toBeFalse();
});

it('takes the token of the form, or of the cookie, from an old browser', function () {
    $browser = new Browser;
    $page = (string) $browser->get('/contact')->getContent();
    preg_match('/name="_token" value="(\w+)"/', $page, $match);
    $server = ['HTTP_ACCEPT' => 'text/html', 'HTTP_SEC_FETCH_SITE' => ''];

    $browser->send('POST', '/contact', ['_token' => $match[1] ?? '', 'email' => 'kim@example.com', 'message' => 'Hello'], server: $server)->assertStatus(303);
    $browser->send('POST', '/contact', ['email' => 'kim@example.com', 'message' => 'Hello'], server: [...$server, 'HTTP_X_XSRF_TOKEN' => $browser->cookies['XSRF-TOKEN']])->assertStatus(303);
    $browser->send('POST', '/contact', ['_token' => 'guess', 'email' => 'kim@example.com', 'message' => 'Hello'], server: $server)->assertStatus(419);
});

it('asks who somebody is on every route with a session, or has a reason here', function () {
    $open = [
        'GET csrf-cookie', 'GET auth/{provider}/redirect', 'GET auth/{provider}/callback', 'POST auth/session', 'GET auth/two-factor-challenge', 'POST auth/two-factor-challenge', 'POST passwords/links', 'GET passwords/reset/{token}',
        'POST passwords/reset', 'GET plans', 'GET pricing', 'GET help/{article}', 'GET contact', 'POST contact', 'GET login', 'POST login', 'GET up', 'GET {fallback}',
        // Who is suspended may sign out.
        'DELETE auth/session',
    ];
    $guarded = collect(Router::getRoutes()->getRoutes())
        ->reject(fn (Route $route) => str_starts_with($route->uri(), 'api/') || str_starts_with($route->uri(), 'uploads/') || in_array("{$route->methods()[0]} {$route->uri()}", $open, true))
        ->each(fn (Route $route) => expect($route->gatherMiddleware())->toContain('auth', RequireActive::class));

    expect($guarded)->toHaveCount(9);
});
