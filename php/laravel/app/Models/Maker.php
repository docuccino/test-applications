<?php

declare(strict_types=1);

namespace App\Models;

use App\Policies\CatalogPolicy;
use Carbon\CarbonImmutable;
use Database\Factories\MakerFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Attributes\UsePolicy;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasManyThrough;
use Illuminate\Database\Eloquent\Relations\HasOneThrough;
use Laravel\Scout\Searchable;

/**
 * @property int $id
 * @property string $name
 * @property string $sort_name
 * @property string $country
 * @property string|null $website
 * @property CarbonImmutable $founded_on
 * @property CarbonImmutable|null $closed_on
 */
#[Fillable(['name', 'country', 'website', 'closed_on'])]
#[UsePolicy(CatalogPolicy::class)]
class Maker extends Model
{
    /** @use HasFactory<MakerFactory> */
    use HasFactory, Searchable;

    /**
     * Where the search looks. What is not here cannot be found out by searching.
     *
     * @return array<string, string|null>
     */
    public function toSearchableArray(): array
    {
        return ['name' => $this->name, 'website' => $this->website];
    }

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['founded_on' => 'immutable_date', 'closed_on' => 'immutable_date'];
    }

    /**
     * Those that were there in a year. The value comes from the query of a request, so it can be anything.
     *
     * @param  Builder<self>  $query
     */
    #[Scope]
    protected function activeIn(Builder $query, mixed $year): void
    {
        $ok = is_string($year) && preg_match('/^[12]\d{3}$/D', $year) === 1;
        abort_unless($ok, 400, 'The filter active_in must be a year.');
        $query->where('founded_on', '<=', "{$year}-12-31")
            ->where(fn (Builder $open) => $open->whereNull('closed_on')->orWhere('closed_on', '>=', "{$year}-01-01"));
    }

    /**
     * @return HasMany<Device, $this>
     */
    public function devices(): HasMany
    {
        return $this->hasMany(Device::class);
    }

    /**
     * @return HasMany<Device, $this>
     */
    public function deployed(): HasMany
    {
        return $this->devices()->where('in_service', true);
    }

    /**
     * @return HasManyThrough<Inspection, Device, $this>
     */
    public function inspections(): HasManyThrough
    {
        return $this->hasManyThrough(Inspection::class, Device::class);
    }

    /**
     * @return HasOneThrough<Inspection, Device, $this>
     */
    public function latestInspection(): HasOneThrough
    {
        return $this->inspections()->one()->latestOfMany('inspected_at');
    }
}
