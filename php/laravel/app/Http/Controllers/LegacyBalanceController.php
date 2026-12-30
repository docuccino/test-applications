<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Credit;
use Illuminate\Http\JsonResponse;

/**
 * For the oldest terminals. They take every status but 200 for a broken line, and dial again. So their errors are in
 * the body: see bootstrap/app.php.
 */
final class LegacyBalanceController
{
    public function show(Credit $credit): JsonResponse
    {
        $credit->refuseExpired();

        return response()->json(['ok' => true, 'balance' => $credit->balance]);
    }
}
