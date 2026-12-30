<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Storeroom;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Storeroom
 */
final class StoreroomResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'floor' => $this->floor,
            'sensor_address' => $this->sensor_address,
            // JSON has no bytes, so they are in Base64.
            'calibration' => base64_encode((string) $this->calibration),
            'settings' => (object) $this->settings,
            'climate' => ['temperature' => $this->climate_temperature, 'humidity' => $this->climate_humidity],
            'updated_at' => $this->updated_at,
        ];
    }
}
