<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Auth\Notifications\ResetPassword;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Illuminate\Support\Facades\Password;
use Symfony\Component\Mailer\Exception\TransportException;
use Tests\Browser;

use function Pest\Laravel\call;
use function Pest\Laravel\getJson;
use function Pest\Laravel\travel;

/** @return array<string, string> */
function newPassword(User $user, string $token, string $password = 'Correct-Horse-9'): array
{
    return ['token' => $token, 'email' => $user->email, 'password' => $password, 'password_confirmation' => $password];
}

it('sends a link that begins with our own address, whatever host the request names', function () {
    Notification::fake();
    $user = somebody(Role::Customer);
    call('POST', 'http://evil.example.org/passwords/links', ['email' => $user->email], server: ['HTTP_ACCEPT' => 'application/json', 'HTTP_X_FORWARDED_HOST' => 'evil.example.org'])->assertAccepted();

    Notification::assertSentTo($user, function (ResetPassword $mail) use ($user): bool {
        return str_starts_with(linkIn($mail, $user), 'http://localhost:8000/passwords/reset/');
    });
});

it('answers the same with and without an account, and when the mail cannot be sent', function () {
    $user = somebody(Role::Customer);
    $browser = new Browser;
    $known = $browser->json('POST', '/passwords/links', ['email' => $user->email])->assertAccepted()->getContent();
    $unknown = $browser->json('POST', '/passwords/links', ['email' => 'nobody@example.com'])->assertAccepted()->getContent();
    travel(2)->minutes();
    Mail::shouldReceive('mailer')->andThrow(new TransportException('The mail server is down.'));
    $broken = $browser->json('POST', '/passwords/links', ['email' => $user->email])->assertAccepted()->getContent();

    expect([$unknown, $broken])->toBe([$known, $known]);

    $why = fn (string $email, string $token) => [
        getJson("/passwords/reset/{$token}?email={$email}")->assertGone()->getContent(),
        (new Browser)->json('POST', '/passwords/reset', [...newPassword($user, $token), 'email' => $email])->assertUnprocessable()->getContent(),
    ];
    expect($why('nobody@example.com', 'nothing'))->toBe($why($user->email, 'nothing'));
});

it('takes the token of one person once, and for an hour', function () {
    $user = somebody(Role::Customer);
    $other = somebody(Role::Customer);
    $token = Password::createToken($user);
    $browser = new Browser;

    $browser->json('POST', '/passwords/reset', newPassword($other, $token))->assertJsonValidationErrorFor('email');
    $browser->json('POST', '/passwords/reset', newPassword($user, $token))->assertNoContent();
    $browser->json('POST', '/passwords/reset', newPassword($user, $token, 'Another-Horse-9'))->assertJsonValidationErrorFor('email');
    expect(Hash::check('Correct-Horse-9', $user->refresh()->password))->toBeTrue()
        ->and(Hash::check('password', $other->refresh()->password))->toBeTrue();

    $late = Password::createToken($user);
    travel(61)->minutes();
    $browser->json('POST', '/passwords/reset', newPassword($user, $late))->assertJsonValidationErrorFor('email');
});

it('lets one of two requests with one token through', function () {
    $user = somebody(Role::Customer);
    $token = Password::createToken($user);
    User::retrieved(fn () => DB::table('users')->where('id', $user->id)->update(['password' => 'the other one']));

    (new Browser)->json('POST', '/passwords/reset', newPassword($user, $token))->assertConflict();
    expect(DB::table('users')->where('id', $user->id)->value('password'))->toBe('the other one');
});

it('ends every token, and leaves the second factor and a suspension alone', function () {
    $user = User::factory()->withSecondFactor()->create(['suspended_at' => now()]);
    $user->createToken('stolen');
    $browser = new Browser;
    $browser->json('POST', '/passwords/reset', newPassword($user, Password::createToken($user)))->assertNoContent();

    $user->refresh();
    expect($user->tokens()->count())->toBe(0)->and($user->two_factor)->not->toBeNull()->and($user->suspended_at)->not->toBeNull();
    $browser->json('GET', '/auth/email/verify')->assertUnauthorized();
});

it('ends a link when the owner changes the password first', function () {
    $user = somebody();
    $token = Password::createToken($user);
    Browser::of($user)->json('PUT', '/api/profile/password', ['current_password' => 'password', 'password' => 'correct-horse-9', 'password_confirmation' => 'correct-horse-9'])->assertNoContent();

    (new Browser)->json('POST', '/passwords/reset', newPassword($user, $token))->assertJsonValidationErrorFor('email');
});

it('refuses a password that the hash would cut', function () {
    $user = somebody(Role::Customer);
    $token = Password::createToken($user);

    (new Browser)->json('POST', '/passwords/reset', newPassword($user, $token, 'Horse-9'.str_repeat('é', 33)))->assertJsonValidationErrorFor('password');
    (new Browser)->json('POST', '/passwords/reset', newPassword($user, $token, 'Horse-9'.str_repeat('é', 32)))->assertNoContent();
});

it('takes no lists where it expects text', function () {
    getJson('/passwords/reset/nothing?email[]=a')->assertStatus(410);
    getJson('/passwords/reset/nothing')->assertStatus(410);
    (new Browser)->json('POST', '/passwords/links', ['email' => ['a@example.com']])->assertUnprocessable();
    (new Browser)->json('POST', '/passwords/reset', ['token' => ['a'], 'email' => ['a'], 'password' => ['a'], 'password_confirmation' => ['a']])->assertUnprocessable();
});

it('sends one person one mail a minute', function () {
    Notification::fake();
    $user = somebody(Role::Customer);
    foreach (range(1, 3) as $i) {
        (new Browser)->json('POST', '/passwords/links', ['email' => strtoupper($user->email)])->assertAccepted();
    }

    Notification::assertSentToTimes($user, ResetPassword::class, 1);
});
