<?php

declare(strict_types=1);

namespace Tests\Evidence;

use PragmaRX\Google2FA\Google2FA;
use stdClass;

/**
 * The codes of a second factor. Each application has secrets of its own, so a code that the reference took becomes one that
 * this application takes. `000000` stays, and is wrong everywhere.
 */
final class Codes
{
    private const string SECRET = 'JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP';

    private const string TAKES_CODES = '#^/(auth/two-factor|api/v2/tokens$)#';

    private string $secret = self::SECRET;

    /** @var list<string> */
    private array $unused = [];

    /** @var array<string, string> The recovery code here, by that of the reference. */
    private array $here = [];

    /**
     * What `users.two_factor` has for somebody who turned it on before.
     */
    public function turnedOn(string $email): string
    {
        $this->secret = self::SECRET;
        $this->unused = array_map(fn (int $number) => sprintf('code%d-%s', $number, substr(sha1($email), 0, 5)), range(1, 8));

        return encrypt(json_encode([
            'secret' => $this->secret,
            'last_step' => 0,
            'recovery_codes' => array_map(fn (string $code) => hash('sha256', $code), $this->unused),
        ], JSON_THROW_ON_ERROR), false);
    }

    public function in(Entry $entry): Entry
    {
        $code = $entry->body instanceof stdClass ? $entry->body->code ?? null : null;
        if (! is_string($code) || $code === '000000' || preg_match(self::TAKES_CODES, $entry->path) !== 1) {
            return $entry;
        }
        $body = clone $entry->body;
        $body->code = ctype_digit($code)
            ? (new Google2FA)->oathTotp($this->secret, intdiv(now()->getTimestamp(), 30))
            : $this->here[$code] ??= array_shift($this->unused) ?? $code;

        return $entry->withBody($body);
    }

    /**
     * Somebody who turns a second factor on puts its secret in their app.
     */
    public function keep(mixed $answer): void
    {
        if ($answer instanceof stdClass && is_string($answer->secret ?? null)) {
            $this->secret = $answer->secret;
        }
    }
}
