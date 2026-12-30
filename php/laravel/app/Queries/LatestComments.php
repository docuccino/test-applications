<?php

declare(strict_types=1);

namespace App\Queries;

use App\Models\Ticket;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Relations\Relation;
use Spatie\QueryBuilder\Includes\IncludeInterface;

/**
 * The last three comments of each ticket, the newest first.
 *
 * @implements IncludeInterface<Ticket>
 */
final class LatestComments implements IncludeInterface
{
    public function __invoke(Builder $query, string $include): void
    {
        $query->with(['comments' => fn (Relation $comments) => $comments->latest('id')->limit(3)]);
    }
}
