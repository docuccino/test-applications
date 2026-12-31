<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\BookingStatus;
use App\Enums\Role;
use App\Models\User;
use App\Support\ReportingService;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Pagination\LengthAwarePaginator;
use Illuminate\Support\Facades\DB;

final class AttendanceController
{
    /** Milliseconds. Somebody is looking at a screen. */
    private const int PATIENCE = 40;

    /**
     * Count the places that were sold for each course, straight from the tables.
     */
    public function index(#[CurrentUser] User $user): JsonResponse
    {
        abort_if($user->role !== Role::Technician, 402, 'Payment Required');

        /** @var LengthAwarePaginator<int, object{course: string, bookings: int|string, seats: int|string, share: float|string}> $rows */
        $rows = DB::table('bookings')
            ->join('slots', 'slots.id', '=', 'bookings.slot_id')
            ->join('courses', 'courses.id', '=', 'slots.course_id')
            ->where('bookings.status', BookingStatus::Confirmed)
            ->select('courses.title as course')
            ->selectRaw('count(*) as bookings, sum(seats) as seats, avg(seats * 1.0 / capacity) as share')
            ->groupBy('courses.id', 'courses.title')
            ->orderBy('courses.id')
            ->paginate(5);

        // Some databases send a sum or an average as text.
        return response()->json($rows->through(fn (object $row) => [
            'course' => $row->course,
            'bookings' => (int) $row->bookings,
            'seats' => (int) $row->seats,
            'share' => (float) $row->share,
        ]));
    }

    /**
     * Ask the reporting service, which can be slow.
     */
    public function forecast(ReportingService $reports): JsonResponse
    {
        $expected = $reports->expected(self::PATIENCE);
        abort_if($expected === null, 504, 'This took too long. Try again in a few minutes.');

        return response()->json(['expected' => $expected]);
    }
}
