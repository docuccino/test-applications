<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\InvoiceStatus;
use App\Models\Customer;
use App\Models\Invoice;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Invoice>
 */
class InvoiceFactory extends Factory
{
    public function definition(): array
    {
        return [
            'customer_id' => Customer::factory(),
            'number' => fake()->unique()->numerify('2026-####'),
            'status' => InvoiceStatus::Sent,
            'currency' => 'EUR',
            'total' => '99.95',
            'issued_on' => today(),
            'due_on' => today()->addDays(30),
        ];
    }
}
