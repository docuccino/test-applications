<?php

declare(strict_types=1);

namespace App\Auth;

use App\Enums\Role;
use App\Models\User;
use Illuminate\Auth\AuthenticationException;
use Illuminate\Auth\SessionGuard;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Str;
use Illuminate\Validation\ValidationException;

/**
 * Signs somebody in with a session. An account with a second factor waits in the session until the code comes.
 */
final readonly class SignIn
{
    private const string WAITING = 'sign_in.waiting';

    private const int MINUTES_TO_WAIT = 10;

    public function __construct(private SecondFactor $secondFactor) {}

    /**
     * Whose password this is. Everything that asks for one to let somebody in goes through here, so the guesses count
     * together, wherever they are made.
     */
    public static function whoKnows(Request $request, string $email, #[\SensitiveParameter] string $password): User
    {
        $guesses = self::countGuess($request, $email);

        // The guard takes as long for an address without an account as for a wrong password.
        $guard = self::guard();
        $user = $guard->validate(['email' => $email, 'password' => $password]) ? $guard->getLastAttempted() : null;
        $user instanceof User || throw ValidationException::withMessages(['email' => __('auth.failed')]);
        $guesses->forget();
        self::refuseSuspended($user);

        return $user;
    }

    /**
     * Sign somebody in by HTTP Basic, without a session. An account with a second factor cannot, because nobody asks for the
     * code there. The answer is the same as for a wrong password.
     */
    public function forThisRequest(Request $request): void
    {
        $guesses = $request->getUser() === null ? null : self::countGuess($request, $request->getUser());
        self::guard()->onceBasic('email', ['role' => Role::Technician, 'two_factor' => null, 'suspended_at' => null]);
        $guesses?->forget();
    }

    /**
     * @return User|null null when it takes a code too
     */
    public function withPassword(Request $request, string $email, #[\SensitiveParameter] string $password, bool $remember): ?User
    {
        $user = self::whoKnows($request, $email, $password);

        return $this->enter($request, $user, $remember);
    }

    /**
     * Whoever a provider vouches for. The second factor is ours, so it is still asked for.
     *
     * @return User|null null when it takes a code too
     */
    public function withProvider(Request $request, User $user): ?User
    {
        self::refuseSuspended($user);

        return $this->enter($request, $user, remember: false);
    }

    private function enter(Request $request, User $user, bool $remember): ?User
    {
        $guard = self::guard();
        if ($guard->check()) {
            $this->leave($request);
        }
        if ($user->two_factor === null) {
            return $this->finish($request, $user, $remember);
        }

        $request->session()->regenerate(destroy: true);
        $request->session()->put(self::WAITING, [
            'user' => $user->id,
            'password' => $guard->hashPasswordForCookie($user->password),
            'remember' => $remember,
            'until' => now()->addMinutes(self::MINUTES_TO_WAIT)->getTimestamp(),
        ]);

        return null;
    }

    /**
     * The account is looked at again, because the password may have changed since, or somebody suspended it.
     */
    public function withCode(Request $request, #[\SensitiveParameter] string $code): User
    {
        /** @var array{user: int, password: string, remember: bool, until: int}|null $waiting */
        $waiting = $request->session()->get(self::WAITING);
        $user = $waiting !== null && $waiting['until'] > now()->getTimestamp() ? User::query()->find($waiting['user']) : null;
        if ($waiting === null || $user?->two_factor === null || ! hash_equals($waiting['password'], self::guard()->hashPasswordForCookie($user->password))) {
            $request->session()->forget(self::WAITING);

            throw new AuthenticationException;
        }
        self::refuseSuspended($user);
        $this->secondFactor->check($user, $code);

        return $this->finish($request, $user, $waiting['remember']);
    }

    public function leave(Request $request): void
    {
        self::guard()->logout();
        $request->session()->invalidate();
        $request->session()->regenerateToken();
    }

    /**
     * The guard gives the session another id, so an id that somebody else knew is worth nothing.
     */
    private function finish(Request $request, User $user, bool $remember): User
    {
        $user->writeIfUnchanged(fn () => self::guard()->login($user, $remember));
        $request->session()->forget([self::WAITING, 'auth.password_confirmed_at']);

        return $user;
    }

    private static function countGuess(Request $request, string $email): Guesses
    {
        $network = Network::of($request);
        // Otherwise somebody could try one password on every address.
        (new Guesses("sign-in:{$network}", 30, 'email', 'auth.throttle'))->count();
        // How an address is written must not give more guesses.
        $guesses = new Guesses('sign-in:'.Str::lower(Str::transliterate($email)).'|'.$network, 3, 'email', 'auth.throttle');
        $guesses->count();

        return $guesses;
    }

    private static function refuseSuspended(User $user): void
    {
        abort_if($user->suspended_at !== null, 403, 'Your account has been suspended.');
    }

    private static function guard(): SessionGuard
    {
        return Auth::guard('web');
    }
}
