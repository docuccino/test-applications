<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\DeviceNetwork;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin DeviceNetwork
 */
final class DeviceNetworkResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return ['address' => $this->address, 'name_servers' => $this->name_servers, 'vlan' => $this->vlan];
    }
}
