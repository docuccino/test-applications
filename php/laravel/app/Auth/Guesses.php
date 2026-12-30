<?php

declare(strict_types=1);

namespace App\Auth;

use App\Exceptions\TooManyGuesses;
use Illuminate\Support\Facades\RateLimiter;

/**
 * Counts how often somebody guesses a password or a code in a minute.
 */
final readonly class Guesses
{
    /**
     * @param  string  $message  a line of `lang`, with the seconds in it
     */
    public function __construct(private string $key, private int $limit, private string $field, private string $message) {}

    /**
     * It counts before the guess is checked. Otherwise many at once would all be checked before the first one counts.
     */
    public function count(): void
    {
        if (RateLimiter::hit($this->key) > $this->limit) {
            $seconds = RateLimiter::availableIn($this->key);

            throw new TooManyGuesses($this->field, __($this->message, ['seconds' => $seconds]), $this->limit, $seconds);
        }
    }

    public function forget(): void
    {
        RateLimiter::clear($this->key);
    }
}
