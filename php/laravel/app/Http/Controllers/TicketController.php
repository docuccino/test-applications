<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Actions\OpenTicket;
use App\Enums\TicketStatus;
use App\Http\Requests\StoreTicketRequest;
use App\Http\Requests\UpdateTicketRequest;
use App\Http\Resources\TicketResource;
use App\Models\Team;
use App\Models\Ticket;
use App\Models\User;
use App\Queries\TicketQuery;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\Pagination\LengthAwarePaginator;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;

final class TicketController
{
    /**
     * The tickets, the most urgent first. Deleted ones are left out, unless `filter[trashed]` asks for them.
     *
     * Like the other lists with pages, it answers with the paginator itself. `TicketResource::collection()` would put the
     * numbers of the pages in `meta`, and every application here has them next to `data`.
     *
     * @return LengthAwarePaginator<int, TicketResource>
     */
    public function index(#[CurrentUser] User $user): LengthAwarePaginator
    {
        return TicketQuery::whatMayRead($user)
            ->paginate(25)
            ->withQueryString()
            ->through(fn (Ticket $ticket) => new TicketResource($ticket));
    }

    /**
     * One ticket, with the conversation about it.
     */
    public function show(#[CurrentUser] User $user, Ticket $ticket): TicketResource
    {
        $ticket->load(['assignee', 'tags', 'rating', 'comments.author', 'attachments'])->loadCount('comments');
        foreach (['customer' => 'customers', 'team' => 'teams'] as $relation => $kind) {
            if ($user->mayRead($kind)) {
                $ticket->load($relation);
            }
        }

        return new TicketResource($ticket);
    }

    public function store(StoreTicketRequest $request, OpenTicket $open): TicketResource
    {
        $fields = $request->validated();
        unset($fields['tag_ids']);

        return new TicketResource($open($fields, $request->array('tag_ids')));
    }

    public function update(UpdateTicketRequest $request, Ticket $ticket): TicketResource
    {
        return new TicketResource(DB::transaction(function () use ($request, $ticket) {
            // Another request can have finished it, or moved it, since the route read it.
            $ticket = Ticket::query()->lockForUpdate()->findOrFail($ticket->id);
            abort_if($ticket->status->isFinished(), 423, "{$ticket->reference} is finished. Open it again to change it.");
            $ticket->fill($request->validated());
            if ($ticket->isDirty('team_id') && $ticket->status === TicketStatus::Open) {
                Team::keepPlaceIn($ticket->team_id);
            }
            $ticket->save();

            return $ticket;
        }));
    }

    /**
     * Hide a ticket. It can be restored.
     */
    public function destroy(Ticket $ticket): Response
    {
        Gate::authorize('delete', $ticket);
        $ticket->delete();

        return response()->noContent();
    }

    public function restore(Ticket $ticket): TicketResource
    {
        Gate::authorize('restore', $ticket);
        DB::transaction(function () use ($ticket): void {
            // Of two requests at once, the second finds nothing to restore.
            $deleted = Ticket::onlyTrashed()->lockForUpdate()->findOrFail($ticket->id);
            if ($deleted->status === TicketStatus::Open) {
                Team::keepPlaceIn($deleted->team_id);
            }
            $deleted->restore();
        });
        $ticket->refresh();

        return new TicketResource($ticket);
    }

    /**
     * Send the caller on to the ticket with this reference.
     */
    public function byReference(string $reference): RedirectResponse
    {
        return to_route('tickets.show', Ticket::query()->where('reference', $reference)->firstOrFail(), 303);
    }
}
