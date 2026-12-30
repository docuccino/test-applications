<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Rating;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Date;
use Illuminate\Support\Facades\Validator;

final class ReportController
{
    /**
     * How many tickets came in since a day, by status or by channel.
     *
     * Only `from` has to be right. Without a good `until` or `by`, it is until today, and by status.
     */
    public function volume(Request $request): JsonResponse
    {
        $request->validate(['from' => ['required', 'date']]);
        $query = Validator::make($request->query(), [
            'from' => ['date'],
            'until' => ['string', 'date', 'after_or_equal:from'],
            'by' => ['string', 'in:status,channel'],
        ])->valid() + ['until' => 'today', 'by' => 'status'];
        $by = $query['by'] === 'channel' ? 'channel' : 'status';

        $counts = Ticket::query()
            ->toBase()
            ->selectRaw("{$by} as name, count(*) as tickets")
            ->whereDate('created_at', '>=', Date::parse($request->string('from')->toString()))
            ->whereDate('created_at', '<=', Date::parse(is_string($query['until']) ? $query['until'] : 'today'))
            ->groupBy($by)
            ->orderBy('name')
            ->get();

        return response()->json(['data' => $counts, 'meta' => ['count' => $counts->count()]]);
    }

    /**
     * Who has the most tickets.
     *
     * @return Collection<int, array{agent: string, open: int}>
     */
    public function workload(): Collection
    {
        return User::query()
            ->whereNot('role', Role::Customer)
            ->withCount(['assignedTickets' => fn (Builder $tickets) => $tickets->whereIn('status', TicketStatus::unfinished())])
            ->orderByDesc('assigned_tickets_count')
            ->orderBy('id')
            ->limit(10)
            ->get()
            ->toBase()
            ->map(fn (User $user) => ['agent' => $user->name, 'open' => $user->assigned_tickets_count]);
    }

    /**
     * What people think of the answers. Without ratings there is nothing to say.
     */
    public function satisfaction(): JsonResponse|Response
    {
        $ratings = Rating::query()->has('ticket');
        $count = $ratings->count();
        if ($count === 0) {
            return response()->noContent();
        }

        return response()->json(['average' => (float) $ratings->avg('score'), 'ratings' => $count])
            ->header('Cache-Control', 'max-age=300, private');
    }
}
