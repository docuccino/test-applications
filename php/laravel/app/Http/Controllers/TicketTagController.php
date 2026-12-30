<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Tag;
use App\Models\Ticket;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

final class TicketTagController
{
    /**
     * Give a ticket exactly the tags that were sent.
     */
    public function update(Request $request, Ticket $ticket): JsonResponse
    {
        Gate::authorize('update', $ticket);
        $request->validate([
            'tag_ids' => ['present', 'list', 'max:10'],
            'tag_ids.*' => ['integer', 'distinct', Rule::exists(Tag::class, 'id')],
        ]);

        $changes = DB::transaction(function () use ($request, $ticket) {
            // A second request waits here. It would add the same tags otherwise.
            Ticket::query()->lockForUpdate()->findOrFail($ticket->id);

            return $ticket->tags()->sync($request->array('tag_ids'));
        });

        return response()->json([
            'attached' => array_values($changes['attached']),
            'detached' => array_values($changes['detached']),
        ]);
    }
}
