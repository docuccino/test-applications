<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Loan;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Loan
 */
final class LoanResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'device_id' => $this->device_id,
            'borrower' => $this->borrower,
            'courier_code' => $this->courier_code,
            'starts_on' => $this->starts_on->toDateString(),
            'due_on' => $this->due_on->toDateString(),
            'device' => new DeviceResource($this->whenLoaded('device')),
        ];
    }
}
