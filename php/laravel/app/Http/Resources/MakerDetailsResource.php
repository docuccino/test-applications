<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Maker;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Maker
 */
final class MakerDetailsResource extends JsonResource
{
    /**
     * @return array<array-key, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'country' => $this->country,
            'founded_on' => $this->founded_on->toDateString(),
            'closed_on' => $this->closed_on?->toDateString(),
            // The domain of a maker that has closed may be somebody else's by now.
            'website' => $this->unless($this->closed_on !== null, $this->website),
            'devices' => DeviceResource::collection($this->whenLoaded('devices')),
            'devices_count' => $this->whenCounted('devices'),
            'deployed' => DeviceResource::collection($this->whenLoaded('deployed')),
            'deployed_count' => $this->whenCounted('deployed'),
            'has_deployed' => $this->whenExistsLoaded('deployed'),
            'inspections' => InspectionResource::collection($this->whenLoaded('inspections')),
            'inspections_count' => $this->whenCounted('inspections'),
            'has_inspections' => $this->whenExistsLoaded('inspections'),
            'latest_inspection' => new InspectionResource($this->whenLoaded('latestInspection')),
            // Nothing adds up to nothing, so without devices these are not there.
            $this->mergeWhen((bool) $this->whenExistsLoaded('devices', default: false), fn () => [
                'replacement_total' => $this->whenAggregated('devices', 'replacement_value', 'sum'),
                'average_height_cm' => $this->whenAggregated('devices', 'dimensions_height_cm', 'avg'),
                'smallest_width_cm' => $this->whenAggregated('devices', 'dimensions_width_cm', 'min'),
                'largest_width_cm' => $this->whenAggregated('devices', 'dimensions_width_cm', 'max'),
            ]),
        ];
    }
}
