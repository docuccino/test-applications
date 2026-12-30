<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Database\Factories\StoreroomFactory;
use Illuminate\Database\Eloquent\Concerns\HasUlids;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

/**
 * @property string $id
 * @property string $name
 * @property int $floor
 * @property float $climate_humidity
 * @property float $climate_temperature
 * @property string|null $sensor_address
 * @property string|null $calibration bytes, as the sensor wants them
 * @property array<string, mixed> $settings
 * @property CarbonImmutable $updated_at
 */
class Storeroom extends Model
{
    /** @use HasFactory<StoreroomFactory> */
    use HasFactory, HasUlids;

    protected $attributes = ['settings' => '{}'];

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'climate_humidity' => 'float',
            'climate_temperature' => 'float',
            'settings' => 'json:unicode',
            'updated_at' => 'immutable_datetime',
        ];
    }
}
