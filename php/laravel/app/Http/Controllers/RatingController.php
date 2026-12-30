<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreRatingRequest;
use App\Http\Resources\RatingResource;
use App\Models\Ticket;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Support\Facades\DB;

final class RatingController
{
    public function show(Ticket $ticket): RatingResource
    {
        return new RatingResource($ticket->rating ?? abort(404, 'Nobody has rated this ticket yet.'));
    }

    /**
     * Write down how happy the customer was. That happens once.
     */
    public function store(StoreRatingRequest $request, Ticket $ticket): RatingResource
    {
        /** @var array{score: int, remark?: string|null} $rating */
        $rating = $request->validated();

        try {
            return DB::transaction(function () use ($ticket, $rating) {
                // Nobody can open the ticket again from here on.
                $ticket = Ticket::query()->lockForUpdate()->findOrFail($ticket->id);
                abort_unless($ticket->status->isFinished(), 409, 'Rate a ticket once it is resolved.');

                return new RatingResource($ticket->rating()->create($rating));
            });
        } catch (UniqueConstraintViolationException) {
            abort(409, 'This ticket has been rated already.');
        }
    }
}
