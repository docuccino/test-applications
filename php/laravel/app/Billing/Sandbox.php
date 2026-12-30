<?php

declare(strict_types=1);

namespace App\Billing;

use Illuminate\Contracts\Cache\LockProvider;
use Illuminate\Contracts\Cache\Repository;
use LogicException;

/**
 * A gateway that moves no money. It keeps to all that a Gateway promises, and its test cards fail the way real ones do.
 */
final readonly class Sandbox implements Gateway
{
    public function __construct(private Repository $cache) {}

    public function charge(string $key, string $token, string $amount, string $currency): string
    {
        $name = 'sandbox:'.hash('sha256', $key);
        $store = $this->cache->getStore();
        assert($store instanceof LockProvider);

        /** @var array{for: string, transaction: string|null, silent: bool} $answer */
        $answer = $store->lock($name.':lock', 10)->block(5, function () use ($name, $token, $amount, $currency) {
            /** @var array{for: string, transaction: string|null, silent: bool}|null $first */
            $first = $this->cache->get($name);
            if ($first !== null) {
                return ['silent' => false] + $first;
            }
            $answer = [
                'for' => "{$amount} {$currency}",
                'transaction' => $token === 'tok_declined' ? null : 'txn_'.substr($name, 8, 24),
                // The money is taken, but nobody hears of it before asking again.
                'silent' => $token === 'tok_timeout',
            ];
            $this->cache->forever($name, $answer);

            return $answer;
        });

        if ($answer['silent']) {
            throw new GatewayUnreachable;
        }
        if ($answer['for'] !== "{$amount} {$currency}") {
            throw new LogicException('The key was used for another payment.');
        }

        return $answer['transaction'] ?? throw new CardDeclined('insufficient funds');
    }
}
