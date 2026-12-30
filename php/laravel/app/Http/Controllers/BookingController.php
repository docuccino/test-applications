<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Actions\BookPlaces;
use App\Auth\Network;
use App\Enums\BookingStatus;
use App\Enums\Feature;
use App\Http\Requests\StoreBookingRequest;
use App\Http\Resources\BookingResource;
use App\Models\Booking;
use App\Models\Slot;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Exceptions\ThrottleRequestsException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\RateLimiter;
use Illuminate\Support\Facades\URL;
use Laravel\Pennant\Feature as Pennant;

final class BookingController
{
    /** For one address of mail, each hour. */
    private const int TRIES = 5;

    /**
     * Book places on a course. A customer who keeps being refused has to wait.
     */
    public function store(StoreBookingRequest $request, BookPlaces $book): JsonResponse
    {
        $left = self::triesLeft($request);
        $user = $request->user('sanctum');
        $booking = $book(
            Slot::query()->announced()->with('course')->findOrFail($request->integer('slot_id')),
            $request->safe(['name', 'email', 'phone', 'seats']),
            $request->integer('seats'),
            $user instanceof User && $user->suspended_at === null ? $user : null,
        );

        return response()->json(new BookingResource($booking), 201, [
            'Location' => route('v2.bookings.show', $booking, absolute: false),
            'X-Bookings-Left' => (string) $left,
        ]);
    }

    /**
     * Read a booking with the link that was mailed to the customer.
     */
    public function show(Booking $booking): BookingResource
    {
        return new BookingResource($booking->load('slot.course'));
    }

    /**
     * Print a booking.
     */
    public function pass(Booking $booking): Response
    {
        abort_if($booking->status === BookingStatus::Cancelled, 410, 'Gone');

        $text = Pennant::value(Feature::PassLayout->value) === 'compact'
            ? "{$booking->seats}×{$booking->id}\n"
            : "{$booking->seats} SEATS\n{$booking->name}\n{$booking->slot->starts_at->toDateTimeString()}\n";

        return response($text, 200, ['Content-Type' => 'text/plain; charset=utf-8', 'Content-Disposition' => 'inline']);
    }

    /**
     * Make the links that a customer can pass on. That of the pass ends after two days.
     */
    public function links(#[CurrentUser] User $user, Booking $booking): JsonResponse
    {
        abort_if($booking->user_id !== $user->id, 403, 'Forbidden');
        $end = now()->addHours(48);

        return response()->json([
            'pass' => ['url' => URL::temporarySignedRoute('v2.bookings.pass', $end, ['booking' => $booking]), 'expires_at' => $end],
            'details' => ['url' => URL::signedRoute('v2.bookings.show', ['booking' => $booking]), 'expires_at' => null],
        ], 201);
    }

    /**
     * Count this try. Where the request comes from counts too, or anybody could use up the tries of somebody else.
     */
    private static function triesLeft(StoreBookingRequest $request): int
    {
        $key = 'bookings:'.Network::of($request).":{$request->string('email')}";
        $tries = RateLimiter::hit($key, 3600);
        if ($tries > self::TRIES) {
            $wait = RateLimiter::availableIn($key);
            throw new ThrottleRequestsException('Too Many Attempts.', headers: [
                'Retry-After' => $wait,
                'X-RateLimit-Limit' => self::TRIES,
                'X-RateLimit-Remaining' => 0,
                'X-RateLimit-Reset' => now()->addSeconds($wait)->getTimestamp(),
            ]);
        }

        return self::TRIES - $tries;
    }
}
