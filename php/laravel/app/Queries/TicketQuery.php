<?php

declare(strict_types=1);

namespace App\Queries;

use App\Models\Comment;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Database\Eloquent\Builder;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\AllowedInclude;
use Spatie\QueryBuilder\AllowedSort;
use Spatie\QueryBuilder\QueryBuilder;

/**
 * What a client may ask of the list of tickets.
 *
 * A token that may not read customers cannot filter by them either. The number of tickets would tell it what it wants
 * to know.
 *
 * @extends QueryBuilder<Ticket>
 */
final class TicketQuery extends QueryBuilder
{
    public static function whatMayRead(User $user): self
    {
        $customers = $user->mayRead('customers');

        return self::for(Ticket::class)
            ->allowedFields()
            ->allowedFilters(...array_filter([
                AllowedFilter::exact('status'),
                AllowedFilter::exact('channel')->ignore('any'),
                AllowedFilter::exact('assignee', 'assignee_id'),
                AllowedFilter::partial('subject'),
                AllowedFilter::custom('priority', new ComparisonFilter),
                AllowedFilter::trashed(),
                AllowedFilter::callback('overdue', self::overdue(...)),
                AllowedFilter::groupOr('search', [AllowedFilter::partial('subject'), AllowedFilter::beginsWith('reference')]),
                $customers ? AllowedFilter::exact('plan', 'customer.plan') : null,
            ]))
            ->allowedIncludes(...array_filter([
                AllowedInclude::relationship('assignee'),
                AllowedInclude::relationship('tags'),
                AllowedInclude::count('commentsCount'),
                AllowedInclude::custom('latestComments', new LatestComments),
                $customers ? AllowedInclude::relationship('customer') : null,
            ]))
            ->allowedSorts(
                AllowedSort::field('created', 'created_at'),
                AllowedSort::field('due', 'due_on'),
                AllowedSort::field('priority'),
                AllowedSort::callback('activity', self::byActivity(...)),
            )
            ->defaultSort('-priority', AllowedSort::field('id'));
    }

    /**
     * @param  Builder<Ticket>  $query
     */
    private static function overdue(Builder $query, mixed $value): void
    {
        $query->when($value === true, fn (Builder $query) => $query->overdue());
    }

    /**
     * @param  Builder<Ticket>  $query
     */
    private static function byActivity(Builder $query, bool $descending): void
    {
        $query->orderBy(
            Comment::query()->selectRaw('count(*)')->whereColumn('ticket_id', 'tickets.id'),
            $descending ? 'desc' : 'asc',
        );
    }
}
