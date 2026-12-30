<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Data\TeamSettings;
use App\Models\Team;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Team>
 */
class TeamFactory extends Factory
{
    public function definition(): array
    {
        return ['name' => fake()->company(), 'slug' => fake()->unique()->slug(2), 'settings' => new TeamSettings(max_open: 50)];
    }
}
