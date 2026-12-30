<?php

declare(strict_types=1);

namespace App\Http\Resources\JsonApi;

use App\Models\Device;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\JsonApi\JsonApiResource;

/**
 * @mixin Device
 */
final class DeviceResource extends JsonApiResource
{
    /** @var array<string, class-string<JsonApiResource>> */
    public array $relationships = ['maker' => MakerResource::class, 'storeroom' => StoreroomResource::class];

    /**
     * @return array<string, mixed>
     */
    public function toAttributes(Request $request): array
    {
        return [
            'serial_number' => $this->serial_number,
            'name' => $this->name,
            'kind' => $this->kind,
            'in_service' => $this->in_service,
            'replacement_value' => $this->replacement_value,
            'purchased_on' => $this->purchased_on?->toDateString(),
        ];
    }

    /**
     * @return array<string, string>
     */
    public function toLinks(Request $request): array
    {
        return ['self' => route('framework.inventory.devices.show', $this->resource)];
    }

    /**
     * @return array<string, int>
     */
    public function toMeta(Request $request): array
    {
        return ['days_owned' => (int) ($this->purchased_on ?? $this->created_at)->diffInDays(now())];
    }
}
