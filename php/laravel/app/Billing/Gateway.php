<?php

declare(strict_types=1);

namespace App\Billing;

/**
 * Charges cards. It charges once for each key, however often it is asked, and gives the first answer again. It knows
 * nothing of our invoices, so each needs keys of its own.
 */
interface Gateway
{
    /**
     * @return string the name of the transaction
     *
     * @throws CardDeclined when no money was taken. After any other error nobody knows, until we ask again with the same key.
     */
    public function charge(string $key, string $token, string $amount, string $currency): string;
}
