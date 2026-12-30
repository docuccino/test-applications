<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Course;
use App\Models\Slot;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Course
 */
final class CourseResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'slug' => $this->slug,
            'title' => $this->title,
            'summary' => $this->summary,
            'stage' => $this->stage->label(),
            'starts_on' => $this->starts_on->toDateString(),
            'ends_on' => $this->ends_on->toDateString(),
            'topics' => TopicResource::collection($this->whenLoaded('topics')),
            'first_slot' => $this->whenLoaded('firstSlot', fn (?Slot $slot) => $slot === null ? null : new SlotResource($slot)),
            'devices' => DeviceResource::collection($this->whenLoaded('devices')),
            'bookings_count' => $this->whenCounted('bookings'),
            'seats_sold' => $this->whenAggregated('bookings', 'seats', 'sum', fn (mixed $seats) => is_numeric($seats) ? (int) $seats : 0),
        ];
    }
}
