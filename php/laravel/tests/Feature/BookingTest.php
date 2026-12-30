<?php

declare(strict_types=1);

use App\Enums\BookingStatus;
use App\Enums\Role;
use App\Enums\Stage;
use App\Models\Booking;
use App\Models\Course;
use App\Models\Slot;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Exceptions;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\Str;

use function Pest\Laravel\flushHeaders;
use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travel;
use function Pest\Laravel\travelTo;
use function Pest\Laravel\withServerVariables;

beforeEach(fn () => travelTo(today()->setHour(12)));

it('sells no more places than there are, and none in the past', function () {
    $slot = Slot::factory()->create(['capacity' => 3]);
    postJson('/api/v2/bookings', aBooking($slot, ['seats' => 2]))->assertCreated();
    postJson('/api/v2/bookings', aBooking($slot, ['seats' => 2]))->assertConflict()->assertJsonPath('remaining', 1);
    postJson('/api/v2/bookings', aBooking($slot, ['seats' => 1]))->assertCreated();

    postJson('/api/v2/bookings', aBooking(Slot::factory()->create(['starts_at' => now()->subMinute()])))->assertGone();
    travel(1)->minutes();
    postJson('/api/v2/bookings', aBooking(Slot::factory()->for(Course::factory()->state(['stage' => Stage::Closed]))->create()))->assertGone();
    expect((int) Booking::query()->sum('seats'))->toBe(3);
});

it('sets only what a form offers', function () {
    $somebody = somebody(Role::Customer);
    $id = postJson('/api/v2/bookings', aBooking(Slot::factory()->create(), ['user_id' => $somebody->id, 'status' => 'cancelled', 'id' => 'x']))
        ->assertCreated()->assertJsonPath('user_id', null)->assertJsonPath('status', 'confirmed')->json('id');
    expect($id)->not->toBe('x');
});

it('takes somebody who is suspended for a guest', function () {
    $user = somebody(Role::Customer);
    $user->forceFill(['suspended_at' => now()])->save();
    postJson('/api/v2/bookings', aBooking(Slot::factory()->create()), tokenOf($user, '*'))->assertCreated()->assertJsonPath('user_id', null);
});

it('stores a phone so that nobody can read it, and shows a part of it', function () {
    $answer = postJson('/api/v2/bookings', aBooking(Slot::factory()->create(), ['phone' => '+44 7700 900123']))->assertCreated()->assertJsonMissingPath('phone');
    expect(DB::table('bookings')->value('phone'))->not->toContain('7700');

    getJson(URL::signedRoute('v2.bookings.show', ['booking' => $answer->json('id')]))->assertOk()->assertJsonPath('phone', '+44************');
});

it('lets nobody use up the tries of somebody else', function () {
    $slot = Slot::factory()->for(Course::factory()->state(['stage' => Stage::Closed]))->create();
    foreach (range(1, 5) as $ignored) {
        postJson('/api/v2/bookings', aBooking($slot))->assertGone();
    }
    postJson('/api/v2/bookings', aBooking($slot, ['email' => 'KIM@example.com', 'email_again' => 'kim@example.com']))->assertTooManyRequests()->assertHeader('Retry-After');
    withServerVariables(['REMOTE_ADDR' => '192.0.2.77']);
    postJson('/api/v2/bookings', aBooking($slot))->assertGone();
});

it('gives links only to whoever booked', function () {
    $owner = somebody(Role::Customer);
    $booking = Booking::factory()->create();
    $booking->forceFill(['user_id' => $owner->id])->save();
    $path = "/api/v2/bookings/{$booking->id}/links";

    postJson($path, [], tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertForbidden();
    postJson($path, [], tokenOf($owner, 'tickets:read'))->assertForbidden();
    postJson('/api/v2/bookings/'.Booking::factory()->create()->id.'/links', [], tokenOf($owner, '*'))->assertForbidden();
    postJson($path, [], tokenOf($owner, 'bookings'))->assertCreated();
});

it('opens a booking only with its own link', function () {
    $booking = Booking::factory()->create();
    $other = Booking::factory()->create();
    $details = URL::signedRoute('v2.bookings.show', ['booking' => $booking->id]);
    $pass = URL::temporarySignedRoute('v2.bookings.pass', now()->addHour(), ['booking' => $booking->id]);

    getJson($details)->assertOk();
    getJson("{$details}&utm_source=mail")->assertOk();
    get($pass)->assertOk();
    foreach ([
        str_replace($booking->id, $other->id, $details), "{$details}&x=1", Str::before($details, '?'), "{$pass}&utm_source=mail",
        str_replace($booking->id, $booking->id.'/pass', $details), preg_replace('/expires=\d+/', 'expires=9999999999', $pass),
        preg_replace('/expires=\d+&/', '', $pass), str_replace('signature=', 'signature[]=', $details),
        // It does not say which bookings there are.
        "/api/v2/bookings/{$other->id}", '/api/v2/bookings/01jzzzzzzzzzzzzzzzzzzzzzzz',
    ] as $wrong) {
        getJson((string) $wrong)->assertForbidden()->assertJsonPath('message', 'Invalid signature.');
    }
    travel(2)->hours();
    getJson($pass)->assertForbidden()->assertJsonPath('message', 'This link has expired.');
});

it('holds a slot for one customer at a time', function () {
    $slot = Slot::factory()->create();
    $holder = somebody(Role::Customer);
    $path = "/api/v2/slots/{$slot->id}/hold";

    postJson($path, ['minutes' => 9999], tokenOf($holder, 'bookings'))->assertStatus(202);
    postJson($path, [], tokenOf(somebody(Role::Customer), 'bookings'))->assertConflict()->assertJsonPath('error', 'slot_held');
    postJson($path, [], tokenOf(somebody(Role::Customer), 'tickets:read'))->assertForbidden();

    postJson('/api/v2/bookings', aBooking($slot), tokenOf(somebody(Role::Customer), '*'))->assertConflict();
    postJson('/api/v2/bookings', aBooking($slot), tokenOf($holder, '*'))->assertCreated();
    app('auth')->forgetGuards();
    travel(16)->minutes();
    flushHeaders();
    postJson('/api/v2/bookings', aBooking($slot, ['email' => 'a@example.com', 'email_again' => 'a@example.com']))->assertCreated();
});

it('refuses a booking of lists without a fault', function () {
    Exceptions::fake();
    $names = ['slot_id', 'name', 'email', 'email_again', 'phone', 'seats'];
    postJson('/api/v2/bookings', array_fill_keys($names, [['a']]))->assertUnprocessable();
    postJson('/api/v2/bookings', aBooking(Slot::factory()->create(), ['phone' => "+44 7700 900123\n"]))->assertCreated();
    postJson('/api/v2/slots/'.Slot::factory()->create()->id.'/hold', ['minutes' => ['a']], tokenOf(somebody(), 'bookings'))->assertUnprocessable();
    Exceptions::assertNothingReported();
});

it('does not log that a slot is full', function () {
    Log::spy();
    postJson('/api/v2/bookings', aBooking(Slot::factory()->create(['capacity' => 1]), ['seats' => 2]))->assertConflict();
    Log::shouldNotHaveReceived('error');
});

it('gives the places of a cancelled booking back', function () {
    $slot = Slot::factory()->create(['capacity' => 3]);
    Booking::factory()->for($slot)->create(['seats' => 1]);
    Booking::factory()->for($slot)->create(['seats' => 2])->forceFill(['status' => BookingStatus::Cancelled])->save();

    getJson('/api/v2/attendance', tokenOf(somebody(Role::Technician), 'bookings'))->assertJsonPath('data.0.bookings', 1)->assertJsonPath('data.0.seats', 1);
    getJson("/api/v2/courses/{$slot->course->slug}")->assertJsonPath('bookings_count', 1);
    postJson('/api/v2/bookings', aBooking($slot, ['seats' => 2]))->assertCreated();
    postJson('/api/v2/bookings', aBooking($slot, ['seats' => 1]))->assertConflict()->assertJsonPath('remaining', 0);
});

it('counts the tries of one IPv6 network together', function () {
    $status = [];
    foreach (range(1, 6) as $i) {
        // Not by the minute, but by the hour.
        travel(61)->seconds();
        $status[] = withServerVariables(['REMOTE_ADDR' => "2001:db8:1:1::{$i}"])->postJson('/api/v2/bookings', aBooking(Slot::factory()->create()))->getStatusCode();
    }

    expect($status)->toBe([201, 201, 201, 201, 201, 429]);
    withServerVariables(['REMOTE_ADDR' => '2001:db8:1:2::1'])->postJson('/api/v2/bookings', aBooking(Slot::factory()->create()))->assertCreated();
});
