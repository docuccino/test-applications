<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Models\Booking;
use App\Models\Slot;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Booking>
 */
class BookingFactory extends Factory
{
    public function definition(): array
    {
        return ['slot_id' => Slot::factory(), 'name' => 'Kim Vale', 'email' => 'kim@example.com', 'seats' => 2];
    }
}
