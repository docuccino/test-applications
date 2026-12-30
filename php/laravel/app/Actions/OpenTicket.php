<?php

declare(strict_types=1);

namespace App\Actions;

use App\Models\Customer;
use App\Models\Team;
use App\Models\Ticket;
use Illuminate\Support\Facades\DB;

/**
 * Stores a new ticket and gives it the reference that a customer quotes on the phone.
 */
final class OpenTicket
{
    /**
     * @param  array<string, mixed>  $fields
     * @param  array<array-key, mixed>  $tagIds
     */
    public function __invoke(array $fields, array $tagIds = []): Ticket
    {
        return DB::transaction(function () use ($fields, $tagIds) {
            $ticket = new Ticket($fields);
            // Nobody can delete the customer from here on, or take the last place in the team.
            Customer::query()->lockForUpdate()->findOrFail($ticket->customer_id);
            Team::keepPlaceIn($ticket->team_id);

            $ticket->save();
            $ticket->forceFill(['reference' => sprintf('HD-%06d', $ticket->id)])->save();
            $ticket->tags()->sync($tagIds);

            return $ticket;
        });
    }
}
