<?php

declare(strict_types=1);

namespace App\Models;

use App\Enums\BookingStatus;
use App\Enums\Stage;
use Carbon\CarbonImmutable;
use Database\Factories\CourseFactory;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasManyThrough;
use Illuminate\Database\Eloquent\Relations\HasOne;
use Illuminate\Database\Eloquent\Relations\MorphToMany;

/**
 * @property int $id
 * @property string $slug
 * @property string $title
 * @property string|null $summary
 * @property Stage $stage
 * @property CarbonImmutable $starts_on
 * @property CarbonImmutable $ends_on
 * @property CarbonImmutable $updated_at
 */
class Course extends Model
{
    /** @use HasFactory<CourseFactory> */
    use HasFactory;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'stage' => Stage::class,
            'starts_on' => 'immutable_date',
            'ends_on' => 'immutable_date',
            'updated_at' => 'immutable_datetime',
        ];
    }

    /**
     * Leaves out the courses that nobody should hear of yet. Every list for customers begins with it.
     *
     * @param  Builder<self>  $query
     */
    #[Scope]
    protected function announced(Builder $query): void
    {
        $query->where('stage', '>', Stage::Draft);
    }

    /**
     * What the course needs, in the order in which it is set up.
     *
     * @return BelongsToMany<Device, $this, CoursePlace, 'place'>
     */
    public function devices(): BelongsToMany
    {
        return $this->belongsToMany(Device::class)
            ->using(CoursePlace::class)
            ->as('place')
            ->withPivot('position', 'instructions')
            ->withTimestamps()
            ->orderByPivot('position')
            ->orderBy('devices.id');
    }

    /**
     * @return HasMany<Slot, $this>
     */
    public function slots(): HasMany
    {
        return $this->hasMany(Slot::class);
    }

    /**
     * @return HasOne<Slot, $this>
     */
    public function firstSlot(): HasOne
    {
        return $this->hasOne(Slot::class)->oldestOfMany('starts_at');
    }

    /**
     * Without the cancelled ones, which take no places.
     *
     * @return HasManyThrough<Booking, Slot, $this>
     */
    public function bookings(): HasManyThrough
    {
        return $this->hasManyThrough(Booking::class, Slot::class)->where('bookings.status', BookingStatus::Confirmed);
    }

    /**
     * @return MorphToMany<Topic, $this>
     */
    public function topics(): MorphToMany
    {
        return $this->morphToMany(Topic::class, 'topicable');
    }
}
