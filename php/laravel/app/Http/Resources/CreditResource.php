<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Credit;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * Why a credit is frozen, and whose it is, is for the staff to look up.
 *
 * @mixin Credit
 */
final class CreditResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'holder' => $this->holder,
            'balance' => $this->balance,
            'expires_on' => $this->expires_on->toDateString(),
            'charges' => CreditChargeResource::collection($this->whenLoaded('charges')),
        ];
    }
}
