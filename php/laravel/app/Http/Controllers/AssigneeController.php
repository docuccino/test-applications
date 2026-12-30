<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\UserData;
use App\Http\Requests\AssignTicketRequest;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Gate;

final class AssigneeController
{
    /**
     * Give a ticket to an agent.
     */
    public function update(AssignTicketRequest $request, Ticket $ticket): JsonResponse
    {
        $agent = User::query()->findOrFail($request->integer('user_id'));
        abort_if($agent->suspended_at !== null, 409, "{$agent->name} can't take on tickets right now.");
        $ticket->assignee()->associate($agent)->save();

        return response()->json(UserData::from($agent))->header('X-Ticket', $ticket->reference);
    }

    /**
     * Put a ticket back in the queue.
     */
    public function destroy(Ticket $ticket): Response
    {
        Gate::authorize('update', $ticket);
        $ticket->assignee()->dissociate()->save();

        return response()->noContent();
    }
}
