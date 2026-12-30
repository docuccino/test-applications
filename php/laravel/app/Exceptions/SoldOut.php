<?php

declare(strict_types=1);

namespace App\Exceptions;

use App\Models\Slot;
use Exception;
use Illuminate\Contracts\Debug\ShouldntReport;
use Illuminate\Http\JsonResponse;

final class SoldOut extends Exception implements ShouldntReport
{
    public function __construct(private readonly Slot $slot, private readonly int $remaining)
    {
        parent::__construct(trans_choice('Only :count place is left.|Only :count places are left.', $remaining));
    }

    public function render(): JsonResponse
    {
        return response()->json([
            'error' => 'sold_out',
            'message' => $this->getMessage(),
            'slot_id' => $this->slot->id,
            'remaining' => $this->remaining,
        ], 409);
    }
}
