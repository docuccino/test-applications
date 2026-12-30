<?php

declare(strict_types=1);

namespace App\Support;

use App\Exceptions\SlotHeld;
use App\Models\Slot;
use App\Models\User;
use Carbon\CarbonImmutable;
use Illuminate\Support\Facades\Cache;

/**
 * Who holds the rest of a slot while they pay. A hold ends by itself, so it is in the cache and not in a table.
 */
final class SlotHolds
{
    /**
     * Hold a slot, or hold it longer.
     */
    public static function place(Slot $slot, User $user, CarbonImmutable $until): void
    {
        $hold = ['user' => $user->id, 'until' => $until->getTimestamp()];
        // Of two customers who ask at once, the second waits here, and hears that it is taken.
        Cache::lock(self::key($slot).':lock', 5)->block(5, function () use ($slot, $user, $hold, $until): void {
            self::check($slot, $user);
            Cache::put(self::key($slot), $hold, $until);
        });
    }

    /**
     * Refuse everybody but the customer who holds the slot.
     */
    public static function check(Slot $slot, ?User $user): void
    {
        /** @var array{user: int, until: int}|null $hold */
        $hold = Cache::get(self::key($slot));
        throw_if($hold !== null && $hold['user'] !== $user?->id, fn () => new SlotHeld(CarbonImmutable::createFromTimestamp($hold['until'] ?? 0)));
    }

    private static function key(Slot $slot): string
    {
        return "slots:{$slot->id}:held";
    }
}
