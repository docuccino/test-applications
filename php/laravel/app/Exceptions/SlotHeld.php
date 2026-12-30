<?php

declare(strict_types=1);

namespace App\Exceptions;

use Carbon\CarbonImmutable;
use Exception;
use Illuminate\Contracts\Debug\ShouldntReport;
use Illuminate\Http\JsonResponse;

/**
 * Another customer is paying for the last places.
 */
final class SlotHeld extends Exception implements ShouldntReport
{
    public function __construct(private readonly CarbonImmutable $until)
    {
        parent::__construct('Somebody else holds these places.');
    }

    public function render(): JsonResponse
    {
        return response()->json(['error' => 'slot_held', 'held_until' => $this->until], 409);
    }
}
