<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Slot;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Slot
 */
final class SlotResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'course_id' => $this->course_id,
            'starts_at' => $this->starts_at,
            'capacity' => $this->capacity,
            'price_cents' => $this->price_cents,
            'course' => new CourseResource($this->whenLoaded('course')),
        ];
    }
}
