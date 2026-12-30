<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\Auth\Events\Verified;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;

/**
 * Checks that people own the address they gave.
 */
final class EmailVerificationController
{
    /**
     * Whether the address still has to be verified.
     */
    public function show(#[CurrentUser] User $user): JsonResponse
    {
        return self::describe($user);
    }

    /**
     * Send the link again.
     */
    public function store(#[CurrentUser] User $user): JsonResponse|Response
    {
        if ($user->hasVerifiedEmail()) {
            return response()->noContent();
        }
        $user->sendEmailVerificationNotification();

        return response()->json(['message' => 'A new link is on its way.'], 202);
    }

    /**
     * Where the link in the mail leads. It is for one person and one address.
     */
    public function update(#[CurrentUser] User $user, string $id, string $hash): JsonResponse
    {
        abort_unless(
            $id === (string) $user->id && hash_equals(sha1($user->getEmailForVerification()), $hash),
            403,
            'This verification link is invalid.',
        );
        if (! $user->hasVerifiedEmail()) {
            $user->writeIfUnchanged($user->markEmailAsVerified(...));
            event(new Verified($user));
        }

        return self::describe($user);
    }

    private static function describe(User $user): JsonResponse
    {
        return response()->json(['email' => $user->email, 'verified' => $user->hasVerifiedEmail()]);
    }
}
