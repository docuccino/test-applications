<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\DeviceKind;
use App\Models\Device;
use App\Models\Maker;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<Device>
 */
class DeviceFactory extends Factory
{
    public function definition(): array
    {
        return ['maker_id' => Maker::factory(), 'serial_number' => fake()->unique()->bothify('####.??##'), 'name' => 'Front desk router', 'kind' => DeviceKind::Router, 'dimensions_width_cm' => 45, 'dimensions_height_cm' => 60, 'replacement_value' => '825.50'];
    }
}
