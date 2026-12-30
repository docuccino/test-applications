<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Slot;
use App\Models\User;
use App\Support\SlotHolds;
use Carbon\CarbonImmutable;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

final class HoldSlot
{
    /**
     * Keep a slot for a customer who is paying, for a quarter of an hour at most.
     */
    public function __invoke(Request $request, #[CurrentUser] User $user, string $slot): JsonResponse
    {
        $found = Slot::query()->announced()->findOrFail($slot);
        $request->validate(['minutes' => ['nullable', 'integer']]);

        $until = CarbonImmutable::now()->addMinutes(min(max($request->integer('minutes'), 5), 15));
        SlotHolds::place($found, $user, $until);

        return response()->json($until, 202);
    }
}
