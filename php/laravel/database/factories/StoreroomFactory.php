<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Models\Storeroom;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Storeroom>
 */
class StoreroomFactory extends Factory
{
    public function definition(): array
    {
        return ['name' => 'Cellar', 'floor' => -1, 'climate_humidity' => 48, 'climate_temperature' => 19.5];
    }
}
