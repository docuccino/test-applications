<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\TicketStatus;
use App\Models\Ticket;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;

final class ResolutionController
{
    /**
     * Resolve many tickets. Each is tried by itself, so one that cannot be resolved does not stop the others. The
     * answer is a 207 with the status of each.
     */
    public function store(Request $request): JsonResponse
    {
        /** @var array{ticket_ids: list<int>} $form */
        $form = $request->validate([
            'ticket_ids' => ['required', 'list', 'max:50'],
            'ticket_ids.*' => ['integer:strict', 'distinct'],
        ]);

        return response()->json(array_map($this->resolve(...), $form['ticket_ids']), 207);
    }

    /**
     * @return array{ticket_id: int, status: int, message: string|null}
     */
    private function resolve(int $id): array
    {
        $ticket = Ticket::query()->find($id);
        [$status, $message] = match (true) {
            $ticket === null => [404, 'Not Found'],
            Gate::denies('update', $ticket) => [403, 'This action is unauthorized.'],
            ! $ticket->status->canBecome(TicketStatus::Resolved) => [409, $ticket->cannotBecome(TicketStatus::Resolved)],
            default => [200, null],
        };
        if ($status === 200) {
            $ticket?->moveTo(TicketStatus::Resolved);
        }

        return ['ticket_id' => $id, 'status' => $status, 'message' => $message];
    }
}
