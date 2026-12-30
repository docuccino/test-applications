<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Auth\SecondFactor;
use App\Auth\SignIn;
use App\Data\TokenData;
use App\Http\Requests\DeviceTokenRequest;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Laravel\Sanctum\PersonalAccessToken;
use Laravel\Sanctum\TransientToken;

/**
 * Tokens for the devices of customers. They end after thirty days.
 */
final class DeviceTokenController
{
    private const int DAYS = 30;

    /**
     * A device of somebody with a second factor first hears that it has to ask for the code.
     */
    public function store(DeviceTokenRequest $request, SecondFactor $secondFactor): JsonResponse
    {
        $user = SignIn::whoKnows($request, $request->string('email')->value(), $request->string('password')->value());

        $code = $request->string('code')->value();
        if ($user->two_factor !== null && $code === '') {
            return response()->json(['two_factor' => true]);
        }
        if ($user->two_factor !== null) {
            $secondFactor->check($user, $code);
        }

        $ends = now()->addDays(self::DAYS);
        $token = $user->writeIfUnchanged(fn () => $user->createToken($request->string('device_name')->value(), $request->scopes(), $ends));

        return response()->json([
            'token' => $token->plainTextToken,
            'expires_at' => $ends->toIso8601ZuluString(),
            'scopes' => $request->scopes(),
        ], 201)->header('Cache-Control', 'no-store');
    }

    /**
     * What the token is that came with the request.
     */
    public function show(#[CurrentUser] User $user): TokenData
    {
        return TokenData::from(self::tokenOf($user) ?? abort(404));
    }

    public function destroy(#[CurrentUser] User $user): Response
    {
        (self::tokenOf($user) ?? abort(401, 'Unauthorized'))->delete();

        return response()->noContent();
    }

    /**
     * Somebody who is signed in with a session has none.
     */
    private static function tokenOf(User $user): ?PersonalAccessToken
    {
        /** @var PersonalAccessToken|TransientToken $token */
        $token = $user->currentAccessToken();

        return $token instanceof PersonalAccessToken ? $token : null;
    }
}
