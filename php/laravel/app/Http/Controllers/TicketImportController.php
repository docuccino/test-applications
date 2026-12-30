<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Actions\OpenTicket;
use App\Enums\Channel;
use App\Enums\Priority;
use App\Models\Customer;
use App\Models\Ticket;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Validator;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

final class TicketImportController
{
    /**
     * Take over tickets from another helpdesk, as a JSON array: all of them, or none.
     */
    public function store(Request $request, OpenTicket $open): JsonResponse
    {
        abort_unless(is_array(json_decode($request->getContent())), 400, 'The request body must be valid JSON.');
        $rows = $request->json()->all();
        abort_unless(count($rows) >= 1 && count($rows) <= 100, 422, 'Send between 1 and 100 tickets.');

        // Another helpdesk may have been less strict, so a subject can be short, and a body can be missing.
        /** @var list<array{customer_email: string, subject: string, body?: string|null, priority?: int|null}> $rows */
        $rows = Validator::validate($rows, [
            '*' => ['array'],
            '*.customer_email' => ['bail', 'required', 'string', Rule::exists(Customer::class, 'email')->withoutTrashed()],
            '*.subject' => ['required', 'string', 'max:150'],
            '*.body' => ['nullable', 'string', 'max:10000'],
            '*.priority' => ['nullable', 'integer', Rule::enum(Priority::class)],
        ], ['*.customer_email.exists' => 'No customer has this email address.']);

        $customers = Customer::query()->whereIn('email', array_column($rows, 'customer_email'))->pluck('id', 'email');
        $tickets = DB::transaction(fn () => array_map(fn (array $row): Ticket => $open([
            'customer_id' => $customers[$row['customer_email']],
            'subject' => $row['subject'],
            'body' => $row['body'] ?? '',
            'priority' => $row['priority'] ?? Priority::Low,
            'channel' => Channel::Web,
        ]), $rows));

        return response()->json([
            'id' => Str::uuid7(),
            'imported' => count($tickets),
            'tickets' => array_column($tickets, 'reference'),
        ], 202);
    }
}
