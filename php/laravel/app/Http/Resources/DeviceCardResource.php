<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Device;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * How the first version shows a device.
 *
 * @mixin Device
 */
final class DeviceCardResource extends JsonResource
{
    /**
     * @return array<string, string>
     */
    public function toArray(Request $request): array
    {
        return [
            'serial' => $this->serial_number,
            'name' => $this->name,
            'maker' => $this->maker->name,
            'size' => "{$this->dimensions_height_cm} × {$this->dimensions_width_cm} cm",
            'value' => $this->replacement_value,
        ];
    }
}
