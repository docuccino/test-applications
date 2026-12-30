<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\Plan;
use App\Models\Customer;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Customer>
 */
class CustomerFactory extends Factory
{
    public function definition(): array
    {
        return [
            'name' => fake()->company(),
            'email' => fake()->unique()->safeEmail(),
            'plan' => Plan::Standard,
            'credit_limit' => 500,
            'address_line1' => '1 Main Street',
            'address_postal_code' => '1234 AB',
            'address_city' => 'Springfield',
            'address_country' => 'NL',
        ];
    }
}
