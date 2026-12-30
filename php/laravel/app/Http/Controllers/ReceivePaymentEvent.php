<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Billing\PayInvoice;
use App\Enums\PaymentEvent;
use App\Http\Requests\PaymentEventRequest;
use App\Models\Invoice;
use Illuminate\Http\JsonResponse;

/**
 * Hears from the payment provider what became of a payment. The key is the one that the gateway got from us, and says
 * which attempt failed.
 */
final class ReceivePaymentEvent
{
    /**
     * The provider may send an event twice, or late, so one that changes nothing is no error.
     */
    public function __invoke(PaymentEventRequest $request, PayInvoice $payments): JsonResponse
    {

        $invoice = Invoice::query()->where('number', $request->string('invoice'))->firstOrFail();
        match ($request->enum('type', PaymentEvent::class)) {
            PaymentEvent::Succeeded => $payments->succeeded($invoice),
            PaymentEvent::Failed => $payments->failed($invoice, $request->string('key')->toString()),
            null => null,
        };

        return response()->json([
            'event' => $request->string('id'),
            'status' => $invoice->refresh()->status,
        ], 202);
    }
}
