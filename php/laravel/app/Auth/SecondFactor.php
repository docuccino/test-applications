<?php

declare(strict_types=1);

namespace App\Auth;

use App\Models\User;
use Illuminate\Support\Str;
use Illuminate\Validation\ValidationException;
use PragmaRX\Google2FA\Google2FA;

/**
 * The code of an app on somebody's phone, or one of the recovery codes for when the phone is gone.
 *
 * What `users.two_factor` keeps is encrypted. A code works once: the time of the last one is kept, and a recovery code is
 * removed. The write needs the account as it was when the code was checked, so of two requests with one code only
 * one gets in.
 */
final readonly class SecondFactor
{
    public const int DIGITS = 6;

    private const int GUESSES = 5;

    private const int RECOVERY_CODES = 8;

    public function __construct(private Google2FA $codes) {}

    public function newSecret(): string
    {
        return $this->codes->generateSecretKey(32);
    }

    /**
     * What the app on the phone reads from a QR code.
     */
    public static function url(User $user, string $secret): string
    {
        $issuer = config()->string('app.name');

        return 'otpauth://totp/'.rawurlencode($issuer).':'.rawurlencode($user->email).'?'.http_build_query(['secret' => $secret, 'issuer' => $issuer]);
    }

    /**
     * A code shows that the secret is in the app. Without that, somebody could lock themselves out.
     *
     * @return list<string> the recovery codes, which nobody can read later
     */
    public function turnOn(User $user, #[\SensitiveParameter] ?string $secret, #[\SensitiveParameter] string $code): array
    {
        abort_if($user->two_factor !== null, 409, 'A second factor is on already.');
        $step = $secret === null ? null : $this->stepOf($secret, $code, 0);
        if ($secret === null || $step === null) {
            throw self::wrong();
        }

        return $this->withNewRecoveryCodes($user, ['secret' => $secret, 'last_step' => $step]);
    }

    /**
     * Use a code, or say that it is wrong.
     */
    public function check(User $user, #[\SensitiveParameter] string $code): void
    {
        $guesses = new Guesses("second-factor:{$user->id}", self::GUESSES, 'code', 'Too many attempts. Please try again in :seconds seconds.');
        $guesses->count();

        $factor = $user->two_factor ?? throw self::wrong();
        $step = $this->stepOf($factor['secret'], $code, $factor['last_step']);
        $left = array_values(array_filter($factor['recovery_codes'], fn (string $hash) => ! hash_equals($hash, self::hash($code))));
        if ($step !== null) {
            $factor['last_step'] = $step;
        } elseif (count($left) < count($factor['recovery_codes'])) {
            $factor['recovery_codes'] = $left;
        } else {
            throw self::wrong();
        }

        $this->write($user, $factor);
        $guesses->forget();
    }

    /**
     * @return list<string>
     */
    public function replaceRecoveryCodes(User $user): array
    {
        $factor = $user->two_factor;
        abort_if($factor === null, 409, 'Turn the second factor on first.');

        return $this->withNewRecoveryCodes($user, $factor);
    }

    public function turnOff(User $user): void
    {
        $this->write($user, null);
    }

    /**
     * @param  array{secret: string, last_step: int}  $factor
     * @return list<string>
     */
    private function withNewRecoveryCodes(User $user, #[\SensitiveParameter] array $factor): array
    {
        $codes = [];
        for ($i = 0; $i < self::RECOVERY_CODES; $i++) {
            $codes[] = Str::random(10).'-'.Str::random(10);
        }
        $this->write($user, [...$factor, 'recovery_codes' => array_map(self::hash(...), $codes)]);

        return $codes;
    }

    /**
     * @param  array{secret: string, last_step: int, recovery_codes: list<string>}|null  $factor
     */
    private function write(User $user, #[\SensitiveParameter] ?array $factor): void
    {
        $user->writeIfUnchanged(fn () => $user->forceFill(['two_factor' => $factor])->save());
    }

    /**
     * The half minute that a code is for, when it is a later one than the last that was used. The one before now and the
     * one after count too, because the clock of a phone is not exact.
     */
    private function stepOf(#[\SensitiveParameter] string $secret, #[\SensitiveParameter] string $code, int $last): ?int
    {
        if (preg_match('/^\d{'.self::DIGITS.'}$/D', $code) !== 1) {
            return null;
        }
        $now = intdiv(now()->getTimestamp(), $this->codes->getKeyRegeneration());
        $step = $this->codes->verifyKeyNewer($secret, $code, $last, 1, $now);

        return is_int($step) ? $step : null;
    }

    /**
     * A recovery code is long and random, so it needs no slow hash.
     */
    private static function hash(#[\SensitiveParameter] string $code): string
    {
        return hash('sha256', $code);
    }

    private static function wrong(): ValidationException
    {
        return ValidationException::withMessages(['code' => __('The provided two-factor authentication code was invalid.')]);
    }
}
