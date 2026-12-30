<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Auth\SecondFactor;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

/**
 * Turning a second factor on and off. The secret waits in the session until a code confirms it.
 */
final readonly class TwoFactorController
{
    private const string SECRET = 'two_factor.secret';

    public function __construct(private SecondFactor $secondFactor) {}

    public function store(Request $request, #[CurrentUser] User $user): JsonResponse
    {
        abort_if($user->two_factor !== null, 409, 'A second factor is on already.');
        $secret = $this->secondFactor->newSecret();
        $request->session()->put(self::SECRET, $secret);

        return response()
            ->json(['secret' => $secret, 'url' => SecondFactor::url($user, $secret)], 201)
            ->header('Cache-Control', 'no-store');
    }

    /**
     * The only answer with the recovery codes in it, until they are replaced.
     */
    public function confirm(Request $request, #[CurrentUser] User $user): JsonResponse
    {
        $request->validate(['code' => ['required', 'string']]);
        $secret = $request->session()->get(self::SECRET);
        $codes = $this->secondFactor->turnOn($user, is_string($secret) ? $secret : null, $request->string('code')->value());
        $request->session()->forget(self::SECRET);

        return self::show($codes);
    }

    public function replaceRecoveryCodes(#[CurrentUser] User $user): JsonResponse
    {
        return self::show($this->secondFactor->replaceRecoveryCodes($user));
    }

    public function destroy(#[CurrentUser] User $user): Response
    {
        $this->secondFactor->turnOff($user);

        return response()->noContent();
    }

    /**
     * @param  list<string>  $codes
     */
    private static function show(array $codes): JsonResponse
    {
        return response()->json(['recovery_codes' => $codes])->header('Cache-Control', 'no-store');
    }
}
