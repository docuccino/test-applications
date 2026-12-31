<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Resources\CreditResource;
use App\Models\Credit;
use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Relations\Relation;
use Illuminate\Http\JsonResponse;

final class CreditStatementController
{
    /**
     * The statement of a month, such as 2026-10. The bank closes a month in the first days of the next.
     */
    public function show(Credit $credit, string $month): JsonResponse
    {
        abort_unless(preg_match('/^\d{4}-(0[1-9]|1[0-2])\z/', $month) === 1, 404, "\"{$month}\" is not a month. Send one such as 2026-10.");
        $begins = CarbonImmutable::parse($month.'-01');
        $ends = $begins->addMonth();
        abort_if($begins->isFuture(), 404, "{$begins->format('F')} has not begun.");
        abort_if($ends->isFuture(), 429, 'This month is not over. Ask again later.', ['Retry-After' => '60']);
        abort_if($ends->addDays(3)->isFuture(), 503, 'The bank is closing the month. Ask again later.', ['Retry-After' => '60']);

        return response()->json(['credit' => new CreditResource($credit->load(['charges' => fn (Relation $charges) => $charges->where('created_at', '>=', $begins)->where('created_at', '<', $ends)->oldest('id')])), 'month' => $begins->format('F Y')]);
    }
}
