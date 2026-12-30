<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Billing\PayInvoice;
use App\Http\Requests\PayInvoiceRequest;
use App\Models\Invoice;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Log;

final class PaymentController
{
    /**
     * Pay an invoice with a card. The same payment sent twice charges once, and gets the first answer.
     */
    public function store(PayInvoiceRequest $request, Invoice $invoice, PayInvoice $pay): JsonResponse
    {
        $key = $request->key();
        $receipt = $pay($invoice, $key, $request->string('token')->toString());
        Log::info('invoice paid', ['invoice' => $invoice->number, 'key' => $key]);

        return response()->json($receipt, 201)->header('Idempotency-Key', $key);
    }
}
