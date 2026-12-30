<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Device;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Device
 */
final class DeviceResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'maker_id' => $this->maker_id,
            'storeroom_id' => $this->storeroom_id,
            'serial_number' => $this->serial_number,
            'name' => $this->name,
            'kind' => $this->kind,
            'dimensions' => ['height_cm' => $this->dimensions_height_cm, 'width_cm' => $this->dimensions_width_cm],
            'replacement_value' => $this->replacement_value,
            'colors' => $this->colors,
            'purchased_on' => $this->whenNotNull($this->purchased_on?->toDateString()),
            'in_service' => $this->in_service,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
            'maker' => new MakerResource($this->whenLoaded('maker')),
            'storeroom' => new StoreroomResource($this->whenLoaded('storeroom')),
            'first_inspection' => new InspectionResource($this->whenLoaded('firstInspection')),
            'current_loan' => new LoanResource($this->whenLoaded('currentLoan')),
            'place' => $this->whenPivotLoadedAs('place', 'course_device', fn () => [
                'position' => $this->place->position,
                'instructions' => $this->place->instructions,
                'updated_at' => $this->place->updated_at,
            ]),
            'topics' => TopicResource::collection($this->whenLoaded('topics')),
        ];
    }
}
