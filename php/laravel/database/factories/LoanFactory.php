<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Models\Device;
use App\Models\Loan;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Loan>
 */
class LoanFactory extends Factory
{
    public function definition(): array
    {
        return ['device_id' => Device::factory(), 'borrower' => 'Garden Centre', 'courier_code' => 'VAN12', 'starts_on' => today(), 'due_on' => today()->addMonth()];
    }
}
