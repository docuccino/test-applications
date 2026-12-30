<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Hash;
use Illuminate\Validation\ValidationException;

/**
 * Asks for the password again, before something that matters. The session remembers it for three hours.
 */
final class ConfirmPassword
{
    public function __invoke(Request $request, #[CurrentUser] User $user): Response
    {
        abort_unless($request->isJson(), 400, 'The request body must be valid JSON.');
        $request->validate(['password' => ['required', 'string']]);
        if (! Hash::check($request->string('password')->value(), $user->password)) {
            throw ValidationException::withMessages(['password' => __('auth.password')]);
        }
        $request->session()->put('auth.password_confirmed_at', now()->getTimestamp());

        return response()->noContent();
    }
}
