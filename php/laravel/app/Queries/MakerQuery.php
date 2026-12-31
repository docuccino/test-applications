<?php

declare(strict_types=1);

namespace App\Queries;

use App\Models\Maker;
use Illuminate\Database\Eloquent\Relations\Relation;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\AllowedInclude;
use Spatie\QueryBuilder\AllowedSort;
use Spatie\QueryBuilder\QueryBuilder;

/**
 * What a client may ask of the makers.
 *
 * @extends QueryBuilder<Maker>
 */
final class MakerQuery extends QueryBuilder
{
    public static function forList(): self
    {
        $byName = AllowedSort::field('name', 'sort_name');

        return self::for(Maker::class)
            ->allowedFields('id', 'name', 'country', 'founded_on', 'website')
            ->allowedFilters(
                AllowedFilter::endsWith('name'),
                AllowedFilter::exact('country')->delimiter('|'),
                AllowedFilter::custom('founded', new ComparisonFilter, 'founded_on'),
                AllowedFilter::exact('closed_on')->nullable(),
                AllowedFilter::scope('active_in'),
                AllowedFilter::groupOr('search', [AllowedFilter::partial('name'), AllowedFilter::partial('website')]),
            )
            ->allowedSorts($byName, 'founded_on')
            ->defaultSort($byName);
    }

    /**
     * Each relation can also be counted, as in `devicesCount`, or only asked for, as in `devicesExists`.
     */
    public static function forOne(Maker $maker): self
    {
        $query = Maker::query()
            ->whereKey($maker->id)
            ->with(['deployed', 'latestInspection'])
            ->withExists(['devices', 'inspections'])
            ->withSum('devices', 'replacement_value')
            ->withAvg('devices', 'dimensions_height_cm')
            ->withMin('devices', 'dimensions_width_cm')
            ->withMax('devices', 'dimensions_width_cm');

        return self::for($query)->allowedFields()->allowedIncludes(
            'devices',
            'deployed',
            'inspections',
            AllowedInclude::callback('recentDevices', fn (Relation $devices) => $devices->whereNotNull('purchased_on')->latest('purchased_on')->limit(1), 'devices'),
        );
    }
}
