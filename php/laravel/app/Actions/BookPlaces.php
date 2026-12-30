<?php

declare(strict_types=1);

namespace App\Actions;

use App\Enums\Stage;
use App\Exceptions\CourseClosed;
use App\Exceptions\SoldOut;
use App\Models\Booking;
use App\Models\Slot;
use App\Models\User;
use App\Support\SlotHolds;
use Illuminate\Support\Facades\DB;

/**
 * Sells places in a slot.
 */
final class BookPlaces
{
    /** From this many on, the training desk has to help. */
    private const int GROUP = 15;

    private const int DESK_OPENS = 10;

    /**
     * @param  array<string, mixed>  $fields
     */
    public function __invoke(Slot $slot, array $fields, int $seats, ?User $user): Booking
    {
        abort_if($slot->starts_at->isPast(), 410, 'This course has already started.', ['X-Reason' => 'past-slot']);
        throw_if($slot->course->stage === Stage::Closed, CourseClosed::class);
        abort_if($seats >= self::GROUP && now()->hour < self::DESK_OPENS, 503, 'Group bookings open again later today.', [
            'Retry-After' => (string) (int) now()->diffInSeconds(today()->setHour(self::DESK_OPENS)),
            'X-Training-Desk' => 'closed',
        ]);
        SlotHolds::check($slot, $user);

        return DB::transaction(function () use ($slot, $fields, $seats, $user) {
            // Whoever books at the same time waits here, or both would get the last places.
            Slot::query()->lockForUpdate()->findOrFail($slot->id);
            $remaining = max($slot->capacity - (int) $slot->bookings()->sum('seats'), 0);
            throw_if($remaining < $seats, fn () => new SoldOut($slot, $remaining));

            $booking = $slot->bookings()->make($fields);
            $booking->forceFill(['user_id' => $user?->id])->save();

            return $booking;
        });
    }
}
