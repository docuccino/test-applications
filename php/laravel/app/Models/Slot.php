<?php

declare(strict_types=1);

namespace App\Models;

use App\Enums\BookingStatus;
use Carbon\CarbonImmutable;
use Database\Factories\SlotFactory;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * One time at which a course is given.
 *
 * @property int $id
 * @property int $course_id
 * @property CarbonImmutable $starts_at
 * @property int $capacity
 * @property int $price_cents
 * @property-read Course $course
 * @property-read int|null $taken only after `withSum('bookings as taken', 'seats')`
 */
class Slot extends Model
{
    /** @use HasFactory<SlotFactory> */
    use HasFactory;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['starts_at' => 'immutable_datetime', 'taken' => 'integer'];
    }

    /**
     * A course that is not announced has no slots, for whoever asks.
     *
     * @param  Builder<self>  $query
     */
    #[Scope]
    protected function announced(Builder $query): void
    {
        $query->whereHas('course', fn (Builder $course) => $course->announced());
    }

    /**
     * @return BelongsTo<Course, $this>
     */
    public function course(): BelongsTo
    {
        return $this->belongsTo(Course::class);
    }

    /**
     * Without the cancelled ones, which take no places.
     *
     * @return HasMany<Booking, $this>
     */
    public function bookings(): HasMany
    {
        return $this->hasMany(Booking::class)->where('bookings.status', BookingStatus::Confirmed);
    }
}
