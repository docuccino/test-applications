<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Casts\PlainDecimal;
use App\Enums\InvoiceStatus;
use App\Http\Requests\StoreInvoiceRequest;
use App\Http\Resources\InvoiceResource;
use App\Models\Invoice;
use App\Models\InvoiceLine;
use App\Models\User;
use App\Support\Taken;
use Brick\Math\BigDecimal;
use Brick\Math\RoundingMode;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\Pagination\LengthAwarePaginator;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\Rule;
use Symfony\Component\HttpFoundation\StreamedResponse;

final class InvoiceController
{
    /**
     * The invoices, the newest first. A filter that makes no sense is left out.
     *
     * @return LengthAwarePaginator<int, InvoiceResource>
     */
    public function index(#[CurrentUser] User $user, Request $request): LengthAwarePaginator
    {
        $filters = Validator::make($request->query(), [
            'status' => ['string', Rule::enum(InvoiceStatus::class)],
            'per_page' => ['integer', 'between:1,100'],
        ])->valid();
        $size = $filters['per_page'] ?? null;

        return Invoice::query()
            ->with($user->mayRead('customers') ? ['customer'] : [])
            ->when($filters['status'] ?? null, fn ($query, $status) => $query->where('status', $status))
            ->when($request->boolean('overdue'), fn ($query) => $query->where('status', InvoiceStatus::Sent)->whereDate('due_on', '<', today()))
            ->latest('issued_on')
            ->orderByDesc('number')
            ->paginate(is_numeric($size) ? (int) $size : 15)
            ->withQueryString()
            ->through(fn (Invoice $invoice) => new InvoiceResource($invoice));
    }

    public function show(#[CurrentUser] User $user, Invoice $invoice): InvoiceResource
    {
        return new InvoiceResource($invoice->load($user->mayRead('customers') ? ['customer', 'lines'] : ['lines']));
    }

    /**
     * Bill a customer. We add the lines up, so no total can be sent.
     */
    public function store(StoreInvoiceRequest $request): InvoiceResource
    {
        /** @var list<array{description: string, quantity: int, unit_price: string}> $sent */
        $sent = $request->validated('lines');
        $lines = array_map(fn (array $line) => new InvoiceLine($line), $sent);

        $invoice = Taken::orWrite('number', fn () => DB::transaction(function () use ($request, $lines) {
            /** @var array<string, string> $columns */
            $columns = $request->safe()->only(['customer_id', 'number', 'currency', 'issued_on', 'due_on']);
            $invoice = new Invoice($columns);
            $invoice->status = InvoiceStatus::Sent;
            $invoice->total = PlainDecimal::format(BigDecimal::sum(0, ...array_map(fn (InvoiceLine $line) => $line->amount(), $lines)));
            $invoice->save();
            $invoice->lines()->saveMany($lines);

            return $invoice;
        }));

        return new InvoiceResource($invoice->load('lines'));
    }

    /**
     * An invoice as text.
     */
    public function download(Invoice $invoice): StreamedResponse
    {
        $invoice->load('customer', 'lines');

        return response()->streamDownload(function () use ($invoice): void {
            echo "Invoice {$invoice->number} for {$invoice->customer->name}\n\n";
            foreach ($invoice->lines as $line) {
                echo "{$line->quantity} x {$line->description}: {$line->amount()->toScale(2, RoundingMode::HalfUp)}\n";
            }
            $total = BigDecimal::of($invoice->total)->toScale(2, RoundingMode::HalfUp);
            echo "\nTotal: {$invoice->currency} {$total}\n";
        }, "invoice-{$invoice->number}.txt", ['Content-Type' => 'text/plain; charset=utf-8']);
    }

    /**
     * Void an invoice. One that was paid, or is being paid, stays as it is.
     */
    public function destroy(Invoice $invoice): InvoiceResource
    {
        $voided = Invoice::query()
            ->whereKey($invoice->id)
            ->whereNotIn('status', [InvoiceStatus::Paying, InvoiceStatus::Paid])
            ->update(['status' => InvoiceStatus::Void]);
        $invoice->refresh();
        abort_if($voided === 0, 409, $invoice->status === InvoiceStatus::Paid
            ? "Invoice {$invoice->number} has been paid, so it can't be voided."
            : "Invoice {$invoice->number} is being paid.");

        return new InvoiceResource($invoice);
    }
}
