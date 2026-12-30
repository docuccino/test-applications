<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Auth\SecondFactor;
use App\Auth\SignIn;
use App\Data\UserData;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

/**
 * The second half of signing in, for those who have a second factor.
 */
final class TwoFactorChallengeController
{
    public function show(): JsonResponse
    {
        return response()->json(['field' => 'code', 'digits' => SecondFactor::DIGITS]);
    }

    /**
     * Takes a recovery code too.
     */
    public function store(Request $request, SignIn $signIn): JsonResponse
    {
        $request->validate(['code' => ['required', 'string']]);

        return response()->json(UserData::from($signIn->withCode($request, $request->string('code')->value())));
    }
}
