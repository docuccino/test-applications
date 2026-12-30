<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\WorkOrder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin WorkOrder
 */
final class WorkOrderResource extends JsonResource
{
    /**
     * @return array<int|string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'code' => $this->code,
            'device_id' => $this->device_id,
            'state' => $this->state,
            'way' => $this->way,
            $this->mergeWhen($this->courier !== null, fn () => [
                'courier' => $this->courier,
                'collect_on' => $this->collect_on?->toDateString(),
            ]),
            'warranty_number' => $this->warranty_number,
            'price_limit' => $this->price_limit,
            'contact' => $this->contact,
            'accessories' => $this->accessories,
            'parts' => $this->parts,
            'self_test' => $this->self_test,
            'technician' => $this->whenLoaded('technician', fn () => $this->technician?->only('id', 'name')),
            'finished_at' => $this->finished_at,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
        ];
    }

    /**
     * Whoever made it is told where it is.
     */
    public function withResponse(Request $request, JsonResponse $response): void
    {
        if ($response->getStatusCode() === 201) {
            $response->header('Location', route('framework.work-orders.show', $this->id));
        }
    }
}
