<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Models\Maker;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Maker>
 */
class MakerFactory extends Factory
{
    public function definition(): array
    {
        return ['name' => fake()->company(), 'sort_name' => fake()->company(), 'country' => 'NL', 'founded_on' => '1985-03-30'];
    }
}
