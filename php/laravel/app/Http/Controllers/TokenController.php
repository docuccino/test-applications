<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Auth\SignIn;
use App\Data\NewTokenData;
use App\Data\SignInData;
use App\Data\TokenData;
use App\Data\UserData;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

final class TokenController
{
    /**
     * Sign a device in with an email address and a password.
     */
    public function store(Request $request, SignInData $data): JsonResponse
    {
        $user = SignIn::whoKnows($request, $data->email, $data->password);
        abort_if($user->two_factor !== null, 403, 'This account has a second factor. Ask for a token at /api/v2/tokens.');

        $token = $user->writeIfUnchanged(fn () => $user->createToken(
            $data->device,
            $data->scopes ?: ['*'],
            $data->expires_in_days === null ? null : now()->addDays($data->expires_in_days),
        ));

        return response()
            ->json(NewTokenData::of($token, UserData::from($user)), 201)
            ->header('Cache-Control', 'no-store');
    }

    /**
     * @return array<TokenData>
     */
    public function index(#[CurrentUser] User $user): array
    {
        return TokenData::collect($user->tokens()->oldest('id')->get()->all());
    }

    /**
     * Only the tokens of the user themselves can be found.
     */
    public function destroy(#[CurrentUser] User $user, string $token): Response
    {
        $user->tokens()->findOrFail($token)->delete();

        return response()->noContent();
    }
}
