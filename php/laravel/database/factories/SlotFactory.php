<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Models\Course;
use App\Models\Slot;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Slot>
 */
class SlotFactory extends Factory
{
    public function definition(): array
    {
        return ['course_id' => Course::factory(), 'starts_at' => now()->addWeek(), 'capacity' => 10, 'price_cents' => 1750];
    }
}
