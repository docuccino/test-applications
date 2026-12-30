<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Enums\Stage;
use App\Models\Booking;
use App\Models\Course;
use App\Models\Device;
use App\Models\Slot;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Exceptions;
use Illuminate\Support\Facades\Http;

use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;

it('shows nobody a course that is not announced', function (Role $role) {
    $course = Course::factory()->create(['stage' => Stage::Draft, 'starts_on' => today()]);
    $slot = Slot::factory()->create(['course_id' => $course->id]);
    $token = tokenOf(somebody($role, admin: true), '*');

    getJson('/api/v2/courses?where[stage]=draft', $token)->assertOk()->assertJsonCount(0, 'data');
    getJson("/api/v2/courses/{$course->slug}", $token)->assertNotFound();
    getJson("/api/v2/courses/{$course->slug}/flyer", $token)->assertNotFound();
    getJson('/api/v2/calendar', $token)->assertOk()->assertExactJson([]);
    postJson('/api/v2/bookings', aBooking($slot), $token)->assertNotFound();
    postJson("/api/v2/slots/{$slot->id}/hold", [], $token)->assertNotFound();
    expect(get('/api/v2/live/slots', $token + ['Accept' => 'text/event-stream'])->streamedContent())->not->toContain('occupancy');
})->with([Role::Customer, Role::Supervisor]);

it('shows the devices of a course only to staff who may read devices', function () {
    $course = Course::factory()->hasAttached(Device::factory(), ['position' => 1])->create();
    $path = "/api/v2/courses/{$course->slug}";
    $suspended = somebody(Role::Technician);
    $suspended->forceFill(['suspended_at' => now()])->save();

    getJson($path)->assertOk()->assertJsonMissingPath('devices');
    foreach ([tokenOf(somebody(Role::Customer), '*'), tokenOf(somebody(), 'tickets:read'), tokenOf($suspended, '*')] as $token) {
        getJson($path, $token)->assertOk()->assertJsonMissingPath('devices');
    }
    getJson($path, tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonCount(1, 'devices')->assertJsonPath('devices.0.place.position', 1);
});

it('does not say that nothing changed to somebody who sent another tag', function () {
    $course = Course::factory()->create();
    $path = "/api/v2/courses/{$course->slug}";
    $tag = (string) getJson($path)->headers->get('ETag');

    getJson($path, ['If-None-Match' => $tag])->assertStatus(304);
    getJson($path, ['If-None-Match' => 'W/"x"'])->assertOk();
});

it('survives a query of lists', function (string $query) {
    Exceptions::fake();
    Course::factory()->create();
    expect(getJson("/api/v2/courses?{$query}")->status())->toBeIn([200, 400]);
    Exceptions::assertNothingReported();
})->with(['where=x', 'where[stage][]=open', 'where[stage][a][b]=open', 'where[title][]=a&where[title][][]=b', 'order_by[]=id', 'with[]=topics', 'where[stage]=true', 'page[]=2', 'order_by=%7C%7C']);

it('writes the flyer so that a title runs nothing', function () {
    $course = Course::factory()->create(['title' => '<script>alert(1)</script>', 'summary' => '<img src=x onerror=alert(1)>']);
    $page = (string) get("/api/v2/courses/{$course->slug}/flyer")->assertOk()->getContent();

    expect($page)->not->toContain('<script>', '<img');
});

it('lets only a technician renumber, one at a time', function () {
    $course = Course::factory()->hasAttached(Device::factory(), ['position' => 3])->create();
    $path = "/api/v2/courses/{$course->slug}/renumber";
    $token = tokenOf(somebody(Role::Technician), 'devices:write');

    postJson($path, [], tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertForbidden();
    postJson($path, [], tokenOf(somebody(Role::Technician), 'devices:read'))->assertForbidden();
    $lock = Cache::lock("renumber:{$course->slug}", 10);
    $lock->get();
    postJson($path, [], tokenOf(somebody(Role::Technician), 'devices:write'))->assertStatus(423)->assertJsonPath('retry', true);
    $lock->release();
    postJson($path, [], tokenOf(somebody(Role::Technician), 'devices:write'))->assertOk()->assertJsonPath('0.place.position', 10);
});

it('asks the carrier nothing but the region', function () {
    Http::preventStrayRequests();
    Http::fake(['status.example.com/*' => Http::response('{}', 302, ['Location' => 'http://127.0.0.1/', 'Set-Cookie' => 'a=b', 'Content-Type' => 'application/json'])]);

    getJson('/api/v2/carrier?region='.urlencode('north&admin=1#/../'))->assertStatus(302)->assertHeaderMissing('Location')->assertHeaderMissing('Set-Cookie');
    getJson('/api/v2/carrier?region[]=x')->assertStatus(302);
    Http::assertSent(fn (Request $request) => str_starts_with($request->url(), 'https://status.example.com/v1/lines?') && ! str_contains($request->url(), '&'));
});

it('takes a form of feedback that makes no sense without a fault', function () {
    Exceptions::fake();
    $form = ['score' => 5, 'course' => ['on' => '2026-11-30'], 'consent' => true];
    foreach ([['score' => [5]], ['liked' => ['a' => 'b']], ['liked' => [['a']]], ['answers' => 'x'], ['answers' => ['a' => ['b']]], ['answers' => array_fill(0, 21, 'x')], ['name' => ['x']], ['course' => ['on' => ['x']]], ['course' => ['on' => '2026-11-30', 'seats' => 'x']]] as $wrong) {
        postJson('/api/v2/feedback', array_merge($form, $wrong))->assertUnprocessable();
    }
    Exceptions::assertNothingReported();
});

it('pages through a list, whatever page is asked for', function (string $page) {
    getJson("/api/v2/languages?page={$page}")->assertOk();
    getJson("/api/v2/languages/feed?page={$page}")->assertOk();
    getJson("/api/v2/courses?page={$page}")->assertOk();
    getJson("/api/articles?page={$page}")->assertOk();
    getJson("/api/admin/users?page={$page}", tokenOf(somebody(admin: true), '*'))->assertOk();
})->with(['-1', '0', '99999999999999999999', '9223372036854775807', 'x']);

it('counts attendance only for technicians with the scope', function () {
    Booking::factory()->create();
    getJson('/api/v2/attendance', tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertStatus(402);
    getJson('/api/v2/attendance', tokenOf(somebody(Role::Technician), 'devices:read'))->assertForbidden();
    getJson('/api/v2/attendance/forecast', tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertForbidden();
    getJson('/api/v2/attendance', tokenOf(somebody(Role::Technician), 'bookings'))->assertOk()->assertJsonPath('data.0.seats', 2)
        ->assertHeader('Cache-Control', 'no-store, private');
});
