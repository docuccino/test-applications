<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\ResetPasswordRequest;
use App\Models\User;
use Illuminate\Auth\Events\PasswordReset;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Password;
use Illuminate\Support\Str;
use Illuminate\Support\Timebox;
use Illuminate\Validation\ValidationException;

/**
 * A new password for somebody who forgot theirs. Nothing here tells whether an address has an account.
 */
final class PasswordResetController
{
    /**
     * Send a link.
     */
    public function store(Request $request): JsonResponse
    {
        $request->validate(['email' => ['required', 'string', 'email']]);
        $email = Str::lower($request->string('email')->value());

        // Nobody waits for the mail. How long it takes, or that it fails, would tell that there is an account.
        defer(fn () => Password::sendResetLink(['email' => $email]));

        return response()->json(['message' => 'If that address has an account, a link is on its way.'], 202);
    }

    /**
     * Tells the page behind the link whether the link still works.
     */
    public function show(Request $request, string $token): JsonResponse
    {
        $email = $request->query('email');
        $email = is_string($email) ? Str::lower($email) : '';
        $works = (new Timebox)->call(function () use ($email, $token): bool {
            $user = User::query()->firstWhere('email', $email);

            return $user !== null && Password::tokenExists($user, $token);
        }, config()->integer('auth.timebox_duration'));
        abort_unless($works, 410, 'This link has expired or was used before.');

        return response()->json(['email' => $email])->withHeaders([
            'Cache-Control' => 'no-store',
            // The address of this page has the token in it.
            'Referrer-Policy' => 'no-referrer',
        ]);
    }

    /**
     * Also ends every token and every session, because one of them may be stolen. A session ends by itself: it only works
     * with the password that it began with.
     */
    public function update(ResetPasswordRequest $request): Response
    {
        $status = Password::reset($request->safe(['email', 'password', 'token']), function (User $user, #[\SensitiveParameter] string $password): void {
            $user->writeIfUnchanged(function () use ($user, $password): void {
                $user->forceFill(['password' => $password, 'remember_token' => Str::random(60)])->save();
                $user->tokens()->delete();
            });
            event(new PasswordReset($user));
        });
        if ($status !== Password::PASSWORD_RESET) {
            throw ValidationException::withMessages(['email' => __(Password::INVALID_TOKEN)]);
        }

        return response()->noContent();
    }
}
