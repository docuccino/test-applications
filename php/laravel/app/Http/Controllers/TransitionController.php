<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\TicketStatus;
use App\Http\Requests\StoreTransitionRequest;
use App\Http\Resources\TicketResource;
use App\Models\Ticket;
use Illuminate\Http\JsonResponse;

final class TransitionController
{
    /**
     * Move a ticket to another status. A closed ticket is archived a little later, so it answers with a 202.
     */
    public function store(StoreTransitionRequest $request, Ticket $ticket): JsonResponse
    {
        $ticket->moveTo($request->status(), $request->reason());

        return (new TicketResource($ticket))->response()->setStatusCode(match ($request->status()) {
            TicketStatus::Resolved => 201,
            TicketStatus::Closed => 202,
            default => 200,
        });
    }
}
