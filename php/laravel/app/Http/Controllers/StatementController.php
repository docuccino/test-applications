<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Casts\PlainDecimal;
use App\Enums\InvoiceStatus;
use App\Enums\Plan;
use App\Models\Customer;
use App\Models\Invoice;
use Brick\Math\BigDecimal;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

final class StatementController
{
    /**
     * What a customer was billed in a period. It needs a paid plan.
     *
     * A status that is not offered is left out, because the statement can do without.
     */
    public function show(Request $request, Customer $customer): JsonResponse
    {
        $customer->requirePlan(Plan::Standard);
        $request->validate([
            'from' => ['required', 'date'],
            'until' => ['required', 'date', 'after_or_equal:from'],
        ]);
        $from = $request->date('from')?->toDateString();
        $until = $request->date('until')?->toDateString();
        $status = $request->query('status');
        $status = in_array($status, [InvoiceStatus::Sent->value, InvoiceStatus::Paid->value], true) ? $status : null;

        $invoices = $customer->invoices()
            ->whereBetween('issued_on', [$from, $until])
            ->when($status, fn ($query) => $query->where('status', $status))
            ->oldest('issued_on')
            ->get();

        return response()->json([
            'customer' => $customer->name,
            'from' => $from,
            'until' => $until,
            'totals' => (object) $invoices->groupBy('status')->map(fn ($invoices) => PlainDecimal::format(
                BigDecimal::sum(0, ...$invoices->map(fn (Invoice $invoice) => $invoice->total)),
            ))->all(),
            'invoices' => $invoices->map(fn (Invoice $invoice) => [
                'number' => $invoice->number,
                'issued_on' => $invoice->issued_on->toDateString(),
                'total' => $invoice->total,
            ]),
        ]);
    }
}
