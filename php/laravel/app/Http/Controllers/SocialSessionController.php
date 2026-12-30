<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Auth\SignIn;
use App\Data\UserData;
use App\Enums\Role;
use App\Enums\SocialProvider;
use App\Models\User;
use GuzzleHttp\Exception\GuzzleException;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Str;
use Laravel\Socialite\Facades\Socialite;
use Laravel\Socialite\Two\InvalidStateException;
use Laravel\Socialite\Two\User as Profile;
use Symfony\Component\HttpFoundation\RedirectResponse;

/**
 * Signing in with an account that somebody has elsewhere.
 */
final readonly class SocialSessionController
{
    public function __construct(private SignIn $signIn) {}

    public function redirect(SocialProvider $provider): RedirectResponse
    {
        self::requireSettings($provider);

        return Socialite::driver($provider->value)->redirect();
    }

    /**
     * Sign in whoever comes back from the provider, and sign new people up.
     */
    public function callback(Request $request, SocialProvider $provider): JsonResponse
    {
        self::requireSettings($provider);
        abort_if($request->query('error') !== null, 403, 'The login was cancelled.');

        try {
            $profile = Socialite::driver($provider->value)->user();
        } catch (InvalidStateException) {
            // Another browser began this, or it took too long.
            abort(403, 'This sign-in has ended. Try again.');
        } catch (GuzzleException $e) {
            report($e);
            abort(502, 'The provider did not answer.');
        }
        assert($profile instanceof Profile);

        $user = $this->signIn->withProvider($request, $this->find($provider, $profile));

        return $user === null
            ? response()->json(['two_factor' => true])->header('Cache-Control', 'no-store')
            : response()->json(UserData::from($user));
    }

    /**
     * Never join an account by its address alone. Whoever has that account signs in with the password that belongs to it.
     */
    private function find(SocialProvider $provider, Profile $profile): User
    {
        $id = (string) $profile->getId();
        abort_if($id === '', 502, 'The provider did not say who you are.');
        $theirs = ['provider' => $provider->value, 'provider_id' => $id];
        $known = User::query()->where($theirs)->first();
        if ($known !== null) {
            return $known;
        }

        $email = Str::lower((string) $profile->getEmail());
        abort_unless($email !== '' && strlen($email) <= 255 && ($profile->getRaw()['email_verified'] ?? null) === true, 403, 'The provider has not confirmed your email address.');

        // Nobody knows this password. Whoever wants one asks for a new one by mail.
        $user = new User(['name' => Str::limit($profile->getName() ?: $email, 80, ''), 'email' => $email, 'password' => Str::password(40)]);
        $user->forceFill([...$theirs, 'role' => Role::Customer, 'timezone' => 'UTC', 'is_admin' => false, 'email_verified_at' => now()]);
        try {
            $user->save();
        } catch (UniqueConstraintViolationException) {
            abort(409, 'This address has an account already. Sign in with its password.');
        }

        return $user->refresh();
    }

    private static function requireSettings(SocialProvider $provider): void
    {
        abort_unless(app()->isLocal() || filled(config("services.{$provider->value}.client_id")), 404);
    }
}
