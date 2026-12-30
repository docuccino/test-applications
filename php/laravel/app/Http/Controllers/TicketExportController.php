<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\TicketStatus;
use App\Http\Resources\TicketResource;
use App\Models\Ticket;
use App\Support\Csv;
use Generator;
use Illuminate\Http\Request;
use Illuminate\Http\StreamedEvent;
use Symfony\Component\HttpFoundation\StreamedJsonResponse;
use Symfony\Component\HttpFoundation\StreamedResponse;

final class TicketExportController
{
    /**
     * Every ticket, row by row: CSV for a spreadsheet, or one JSON array.
     */
    public function show(Request $request): StreamedResponse
    {
        $tickets = Ticket::query()->lazyById(500);
        $unbuffered = ['X-Accel-Buffering' => 'no'];

        if ($request->prefers(['application/json', 'text/csv']) !== 'text/csv') {
            return new StreamedJsonResponse($tickets->map(fn (Ticket $ticket) => new TicketResource($ticket)), 200, $unbuffered);
        }

        return response()->streamDownload(function () use ($tickets) {
            Csv::write(['reference', 'subject', 'status', 'priority']);
            foreach ($tickets as $ticket) {
                Csv::write([$ticket->reference, $ticket->subject, $ticket->status->value, $ticket->priority->label()]);
            }
        }, 'tickets.csv', ['Content-Type' => 'text/csv; charset=utf-8', ...$unbuffered]);
    }

    /**
     * How far the queue has been worked through, one status at a time.
     */
    public function progress(): StreamedResponse
    {
        return response()->eventStream(function (): Generator {
            foreach ([TicketStatus::Open, TicketStatus::Pending, TicketStatus::Resolved] as $status) {
                yield new StreamedEvent('count', [
                    'status' => $status,
                    'tickets' => Ticket::query()->where('status', $status)->count(),
                ]);
            }
        });
    }
}
