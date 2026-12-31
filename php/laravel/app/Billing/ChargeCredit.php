<?php

declare(strict_types=1);

namespace App\Billing;

use App\Models\Credit;
use App\Models\CreditCharge;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Support\Facades\DB;

/**
 * Takes an amount off a prepaid credit.
 */
final readonly class ChargeCredit
{
    public function __invoke(Credit $credit, int $amount, string $reference): CreditCharge
    {
        if ($credit->frozen_by !== null) {
            throw new CreditFrozen($credit->frozen_by);
        }
        $credit->refuseExpired();
        if ($amount > $credit->balance) {
            throw new InsufficientFunds($credit->balance, $amount);
        }
        $this->askIssuer($reference);

        try {
            return DB::transaction(function () use ($credit, $amount, $reference) {
                $charge = $credit->charges()->create(['amount' => $amount, 'reference' => $reference]);
                // The balance is checked again here, so two charges at once cannot spend it twice.
                $taken = Credit::query()->whereKey($credit->id)->whereNull('frozen_by')->where('balance', '>=', $amount)->decrement('balance', $amount);
                if ($taken === 0) {
                    throw new InsufficientFunds($credit->refresh()->balance, $amount);
                }

                return $charge;
            });
        } catch (UniqueConstraintViolationException) {
            abort(409, "Reference {$reference} was used before.");
        }
    }

    /**
     * Stands in for the company that issued the credit. Like Sandbox, it decides by what it is sent.
     */
    private function askIssuer(string $reference): void
    {
        match ($reference) {
            'TEST-DECLINE' => throw new IssuerRefused('05'),
            'TEST-LIMIT' => throw new IssuerRefused('65', seconds: 90),
            'TEST-DOWN' => abort(502, 'The issuer did not answer, and nothing was charged. Send the same reference again.'),
            default => null,
        };
    }
}
