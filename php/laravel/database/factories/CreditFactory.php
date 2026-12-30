<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Models\Credit;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Credit>
 */
class CreditFactory extends Factory
{
    public function definition(): array
    {
        return ['holder' => fake()->name(), 'balance' => 5000, 'expires_on' => today()->addYear()];
    }
}
