<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Auth\Notifications\VerifyEmail;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Notification;
use Tests\Browser;

function newcomer(): User
{
    $user = somebody(Role::Customer);
    $user->forceFill(['email_verified_at' => null])->save();

    return $user;
}

/** The path of the link in the mail. */
function linkFor(User $user, string $host = 'http://localhost'): string
{
    Notification::fake();
    $browser = new Browser($host);
    $browser->json('POST', '/auth/session', ['email' => $user->email, 'password' => 'password'])->assertOk();
    $browser->json('POST', '/auth/email/verification-notification')->assertAccepted();
    $link = '';
    Notification::assertSentTo($user, function (VerifyEmail $mail) use ($user, &$link): bool {
        $link = linkIn($mail, $user);

        return true;
    });
    expect($link)->toStartWith('http://localhost:8000/auth/email/verify/');

    return substr($link, strlen('http://localhost:8000'));
}

it('sends a link that begins with our own address, whatever host the request names', function () {
    $user = newcomer();
    Browser::of($user)->json('GET', linkFor($user, 'http://evil.example.org'))->assertOk()->assertJsonPath('verified', true);
});

it('verifies only the address that the link was sent to', function () {
    $user = newcomer();
    $link = linkFor($user);
    $user->forceFill(['email' => 'another@example.com'])->save();

    Browser::of($user)->json('GET', $link)->assertForbidden()->assertJson(['message' => 'This verification link is invalid.']);
    expect($user->refresh()->email_verified_at)->toBeNull();
});

it('does not verify when the address changes at the same moment', function () {
    $user = newcomer();
    $link = linkFor($user);
    $browser = Browser::of($user);
    User::retrieved(fn () => DB::table('users')->where('id', $user->id)->update(['email' => 'another@example.com']));

    $browser->json('GET', $link)->assertConflict();
    expect(DB::table('users')->where('id', $user->id)->value('email_verified_at'))->toBeNull();
});

it('refuses a link that somebody changed', function (string $what, string $by) {
    $user = newcomer();
    $link = (string) preg_replace($what, $by, linkFor($user));

    Browser::of($user)->json('GET', $link)->assertForbidden();
    expect($user->refresh()->email_verified_at)->toBeNull();
})->with([
    'later' => ['/expires=\d+/', 'expires=9999999999'],
    'without an end' => ['/expires=\d+&/', ''],
    'without a signature' => ['/&signature=\w+/', ''],
    'for somebody else' => ['#verify/\d+#', 'verify/999'],
    'with a list' => ['/signature=/', 'signature[]='],
]);
