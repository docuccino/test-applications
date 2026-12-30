<?php

declare(strict_types=1);

namespace App\Queries;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;
use Spatie\QueryBuilder\Enums\FilterOperator;
use Spatie\QueryBuilder\Filters\FiltersOperator;

/**
 * A value such as `3`, `>2` or `<=2`. The filter of the package fails on an operator without a value, which this one
 * leaves out.
 *
 * @extends FiltersOperator<Model>
 */
final class ComparisonFilter extends FiltersOperator
{
    public function __construct()
    {
        parent::__construct(false, FilterOperator::DYNAMIC, 'and');
    }

    public function __invoke(Builder $query, mixed $value, string $property): void
    {
        if (is_string($value) && trim($value, '<>=! ') === '') {
            return;
        }

        parent::__invoke($query, $value, $property);
    }
}
