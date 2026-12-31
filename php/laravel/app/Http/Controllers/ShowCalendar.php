<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Course;
use Carbon\CarbonImmutable;
use Illuminate\Http\JsonResponse;

final class ShowCalendar
{
    /**
     * Which courses start in a year, or in one month of it, by day.
     */
    public function __invoke(?string $year = null, ?string $month = null): JsonResponse
    {
        abort_if($month !== null && ((int) $month < 1 || (int) $month > 12), 404, __('There is no month :month.', ['month' => $month]));
        $first = CarbonImmutable::create((int) ($year ?? now()->year), (int) ($month ?? 1)) ?? abort(404);

        $days = Course::query()->announced()
            ->whereBetween('starts_on', [$first->toDateString(), ($month === null ? $first->endOfYear() : $first->endOfMonth())->toDateString()])
            ->orderBy('starts_on')
            ->orderBy('id')
            ->get()
            ->groupBy(fn (Course $course) => $course->starts_on->toDateString())
            ->map(fn ($courses, string $day) => ['on' => $day, 'courses' => $courses->pluck('title')]);

        return response()->json($days->values());
    }
}
