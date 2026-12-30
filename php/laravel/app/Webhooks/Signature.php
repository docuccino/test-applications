<?php

declare(strict_types=1);

namespace App\Webhooks;

/**
 * Signs what one application sends another, so that nobody else can send it.
 */
final class Signature
{
    /** Seconds that a signature may be old, or ahead of our clock. */
    private const int TOLERANCE = 300;

    /**
     * @return string "t=<unix time>,v1=<HMAC-SHA256>"
     */
    public static function of(string $secret, int $time, string $body): string
    {
        return "t={$time},v1=".hash_hmac('sha256', "{$time}.{$body}", $secret);
    }

    /**
     * Whether a signature was made with the secret, for this body and in the last minutes. An old one is refused, so that
     * nobody can send again what they once saw.
     */
    public static function matches(string $signature, string $secret, string $body): bool
    {
        if ($secret === '' || preg_match('/^t=(\d{1,11}),v1=[0-9a-f]{64}\z/', $signature, $match) !== 1) {
            return false;
        }
        $time = (int) $match[1];

        return abs(now()->getTimestamp() - $time) <= self::TOLERANCE && hash_equals(self::of($secret, $time, $body), $signature);
    }
}
