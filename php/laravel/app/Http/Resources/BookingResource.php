<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Booking;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Support\Str;

/**
 * @mixin Booking
 */
final class BookingResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'slot_id' => $this->slot_id,
            'user_id' => $this->user_id,
            'name' => $this->name,
            'email' => $this->email,
            'seats' => $this->seats,
            'status' => $this->status,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
            // Whoever has the link reads this. So it shows only which phone it is, to somebody who knows it.
            'phone' => $this->when($this->phone !== null && $this->relationLoaded('slot'), fn () => Str::mask((string) $this->phone, '*', 3)),
            'slot' => new SlotResource($this->whenLoaded('slot')),
        ];
    }
}
