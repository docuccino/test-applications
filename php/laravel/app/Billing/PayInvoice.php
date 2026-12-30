<?php

declare(strict_types=1);

namespace App\Billing;

use App\Enums\InvoiceStatus;
use App\Http\Resources\InvoiceResource;
use App\Models\Invoice;
use App\Models\Payment;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Str;
use Throwable;

/**
 * Charges a card for a whole invoice. The same key again gets the first receipt, and charges nothing.
 *
 * An invoice stays "paying" as long as its payment may have taken money. Then only the same key can go on with it.
 */
final readonly class PayInvoice
{
    /** Seconds, more than the gateway takes to answer. After them nobody is charging the card any more. */
    private const int PATIENCE = 60;

    public function __construct(private Gateway $gateway) {}

    /**
     * @return array<string, mixed> the receipt
     */
    public function __invoke(Invoice $invoice, string $key, string $token): array
    {
        $payment = $this->claim($invoice, $key) ?? $this->earlier($invoice, $key);
        if ($payment->receipt !== null) {
            return $payment->receipt;
        }

        try {
            $transaction = $this->gateway->charge(self::gatewayKey($payment), $token, $invoice->total, $invoice->currency);

            return $this->settle($invoice, $payment, $transaction);
        } catch (CardDeclined $e) {
            $this->release($payment);
            throw $e;
        } catch (Throwable $e) {
            $payment->update(['charging_until' => now()]);
            throw $e;
        }
    }

    /**
     * The provider says that it has the money. We may have stopped while it charged the card, and know nothing of it.
     */
    public function succeeded(Invoice $invoice): void
    {
        Invoice::query()
            ->whereKey($invoice->id)
            ->whereIn('status', [InvoiceStatus::Sent, InvoiceStatus::Paying])
            ->update(['status' => InvoiceStatus::Paid, 'paid_at' => now()]);
    }

    /**
     * The provider says that it took no money for the key that it got from us. An attempt that is not there any more, or
     * that was for another invoice, changes nothing.
     */
    public function failed(Invoice $invoice, string $gatewayKey): void
    {
        $payment = Payment::query()
            ->where('invoice_id', $invoice->id)
            ->where('idempotency_key', Str::after($gatewayKey, "{$invoice->id}:"))
            ->first();
        if ($payment !== null && $gatewayKey === self::gatewayKey($payment)) {
            $this->release($payment);
        }
    }

    /**
     * Two clients may well choose the same key, such as "attempt-1".
     */
    private static function gatewayKey(Payment $payment): string
    {
        return "{$payment->invoice_id}:{$payment->idempotency_key}";
    }

    /**
     * Take an invoice for this payment only. It is one update with a condition, so of many requests at once a single
     * one gets it.
     */
    private function claim(Invoice $invoice, string $key): ?Payment
    {
        return DB::transaction(function () use ($invoice, $key) {
            $claimed = Invoice::query()->whereKey($invoice->id)->where('status', InvoiceStatus::Sent)->update(['status' => InvoiceStatus::Paying]);

            return $claimed === 0 ? null : Payment::query()->create([
                'invoice_id' => $invoice->id,
                'idempotency_key' => $key,
                'charging_until' => now()->addSeconds(self::PATIENCE),
            ])->refresh();
        });
    }

    /**
     * The payment that had this key before, when it is settled or when nobody is working on it.
     */
    private function earlier(Invoice $invoice, string $key): Payment
    {
        $payment = Payment::query()->where('invoice_id', $invoice->id)->where('idempotency_key', $key)->first();
        if ($payment?->receipt !== null) {
            return $payment;
        }
        $taken = $payment === null ? 0 : Payment::query()
            ->whereKey($payment->id)
            ->whereNull('receipt')
            ->where('charging_until', '<=', now())
            ->update(['charging_until' => now()->addSeconds(self::PATIENCE)]);
        if ($payment !== null && $taken > 0) {
            return $payment;
        }

        $number = $invoice->number;
        match ($invoice->refresh()->status) {
            InvoiceStatus::Paid => abort(409, 'The invoice has already been paid.'),
            InvoiceStatus::Void => abort(410, "Invoice {$number} was voided."),
            InvoiceStatus::Draft => abort(409, "Invoice {$number} was not sent yet."),
            default => abort(409, "Invoice {$number} is being paid. Ask again in a moment."),
        };
    }

    /**
     * Mark the invoice as paid, and keep the receipt for a request that is sent again.
     *
     * @return array<string, mixed>
     */
    private function settle(Invoice $invoice, Payment $payment, string $transaction): array
    {
        return DB::transaction(function () use ($invoice, $payment, $transaction) {
            $invoice->refresh()->forceFill(['status' => InvoiceStatus::Paid, 'paid_at' => $invoice->paid_at ?? now()])->save();
            $payment->update(['receipt' => [
                'transaction' => $transaction,
                'amount' => $invoice->total,
                'currency' => $invoice->currency,
                'invoice' => InvoiceResource::make($invoice)->resolve(),
            ]]);

            return $payment->receipt ?? [];
        });
    }

    /**
     * Give the invoice back after a payment that took no money.
     */
    private function release(Payment $payment): void
    {
        DB::transaction(function () use ($payment): void {
            $deleted = Payment::query()->whereKey($payment->id)->whereNull('receipt')->delete();
            if ($deleted > 0) {
                Invoice::query()->whereKey($payment->invoice_id)->where('status', InvoiceStatus::Paying)->update(['status' => InvoiceStatus::Sent]);
            }
        });
    }
}
