<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\Stage;
use App\Models\Course;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Course>
 */
class CourseFactory extends Factory
{
    public function definition(): array
    {
        return [
            'slug' => fake()->unique()->slug(2), 'title' => 'Your First Router', 'stage' => Stage::Open,
            'starts_on' => today()->subMonth(), 'ends_on' => today()->addMonths(3),
        ];
    }
}
