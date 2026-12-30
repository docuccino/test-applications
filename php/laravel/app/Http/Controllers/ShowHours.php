<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;

final class ShowHours
{
    /**
     * When the helpdesk is open. A day is an object with two times, or the word "closed".
     */
    public function __invoke(): JsonResponse
    {
        return response()->json([
            'week' => [
                'monday' => 'closed',
                'tuesday' => ['from' => '10:00', 'to' => '17:00'],
                'friday' => ['from' => '10:00', 'to' => '21:30'],
            ],
            'timezone' => 'Europe/Amsterdam',
            'fee' => null,
            'last_call_minutes' => 30,
        ]);
    }
}
