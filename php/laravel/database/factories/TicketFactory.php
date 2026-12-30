<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\Channel;
use App\Enums\Priority;
use App\Models\Customer;
use App\Models\Ticket;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Ticket>
 */
class TicketFactory extends Factory
{
    public function definition(): array
    {
        return [
            'reference' => fake()->unique()->numerify('HD-######'),
            'customer_id' => Customer::factory(),
            'subject' => fake()->sentence(),
            'body' => fake()->paragraph(),
            'priority' => Priority::Normal,
            'channel' => Channel::Email,
        ];
    }
}
