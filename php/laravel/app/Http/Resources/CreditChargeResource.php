<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\CreditCharge;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin CreditCharge
 */
final class CreditChargeResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'credit_id' => $this->credit_id,
            'amount' => $this->amount,
            'reference' => $this->reference,
            'created_at' => $this->created_at,
        ];
    }
}
