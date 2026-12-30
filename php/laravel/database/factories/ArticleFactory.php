<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\ArticleStatus;
use App\Models\Article;
use App\Models\Category;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Article>
 */
class ArticleFactory extends Factory
{
    public function definition(): array
    {
        return [
            'user_id' => User::factory(),
            'category_id' => Category::factory(),
            'slug' => fake()->unique()->slug(),
            'title' => fake()->sentence(),
            'body' => fake()->paragraph(),
        ];
    }

    public function published(): static
    {
        return $this->state(['status' => ArticleStatus::Published, 'published_at' => now()]);
    }
}
