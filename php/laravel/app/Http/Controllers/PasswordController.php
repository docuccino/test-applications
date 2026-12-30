<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\PasswordChange;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Password;
use Illuminate\Support\Str;

final class PasswordController
{
    /**
     * A new password also ends every token, every other session, and a link to reset the password, because one of them may
     * be stolen.
     */
    public function update(#[CurrentUser] User $user, PasswordChange $data): Response
    {
        $user->writeIfUnchanged(function () use ($user, $data) {
            $user->forceFill(['password' => $data->password, 'remember_token' => Str::random(60)])->save();
            $user->tokens()->delete();
            Password::deleteToken($user);
        });

        return response()->noContent();
    }
}
