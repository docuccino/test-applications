<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Customer;
use App\Models\User;
use App\Models\Visit;
use Illuminate\Support\Facades\Exceptions;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;
use function Pest\Laravel\travelTo;

/**
 * @param  array<string, mixed>  $fields
 * @return array<string, mixed>
 */
function aVisit(array $fields = []): array
{
    return ['place' => ['type' => 'on_site', 'room' => '2.04'], 'starts_at' => '2027-03-01T09:00:00Z', 'ends_at' => '2027-03-01T10:00:00Z', ...$fields];
}

function plannedBy(User $technician, ?Customer $customer = null, string $day = '2027-03-01'): Visit
{
    return Visit::query()->create([
        'customer_id' => ($customer ?? Customer::factory()->create())->id, 'technician_id' => $technician->id,
        'place' => ['type' => 'on_site', 'room' => '2.04'], 'starts_at' => "{$day} 09:00:00", 'ends_at' => "{$day} 10:00:00",
    ]);
}

/** @return array<string, string> */
function basic(string $email, string $password = 'password'): array
{
    app('auth')->forgetGuards();

    return ['Authorization' => 'Basic '.base64_encode("{$email}:{$password}")];
}

beforeEach(fn () => travelTo('2027-02-01 09:00:00'));

it('takes the technician and the customer from the request, and not from the body', function () {
    [$technician, $other] = [somebody(Role::Technician), somebody(Role::Technician)];
    [$customer, $elsewhere] = Customer::factory()->count(2)->create();

    postJson("/api/framework/customers/{$customer->id}/visits", aVisit([
        'technician_id' => $other->id, 'technicianId' => $other->id, 'customer_id' => $elsewhere->id, 'customerId' => $elsewhere->id, 'id' => 'mine',
    ]), tokenOf($technician, 'customers:write'))->assertCreated();

    $visit = Visit::query()->sole();
    expect([$visit->technician_id, $visit->customer_id])->toBe([$technician->id, $customer->id])->and($visit->id)->not->toBe('mine');
});

it('answers a plan that makes no sense with a 422', function (string $name, mixed $value) {
    Exceptions::fake();
    $customer = Customer::factory()->create();
    postJson("/api/framework/customers/{$customer->id}/visits", aVisit([$name => $value]), tokenOf(somebody(Role::Technician), 'customers:write'))->assertUnprocessable();
    Exceptions::assertNothingReported();
})->with([
    'place is text' => ['place', 'here'],
    'place is a list' => ['place', ['on_site']],
    'type is a list' => ['place', ['type' => ['on_site'], 'room' => '1']],
    'type is a number' => ['place', ['type' => 1, 'room' => '1']],
    'type is null' => ['place', ['type' => null]],
    'room of the other kind' => ['place', ['type' => 'remote', 'room' => '1']],
    'a link that is a script' => ['place', ['type' => 'remote', 'link' => 'javascript:alert(1)']],
    'a link without a lock' => ['place', ['type' => 'remote', 'link' => 'http://meet.example.com']],
    'time is a list' => ['starts_at', ['2027-03-01T09:00:00Z']],
    'time without a zone' => ['starts_at', '2027-03-01T09:00:00'],
    'far away' => ['ends_at', '2999-03-01T09:00:00Z'],
    'note is a list' => ['note', ['x']],
]);

it('reads a time in its own zone', function () {
    $customer = Customer::factory()->create();
    postJson("/api/framework/customers/{$customer->id}/visits", aVisit(['starts_at' => '2027-03-01T09:00:00+02:00']), tokenOf(somebody(Role::Technician), 'customers:write'))
        ->assertCreated()->assertJsonPath('data.starts_at', '2027-03-01T07:00:00Z')->assertJsonPath('data.minutes', 180);
});

it('sets a value that is worked out by itself', function () {
    $customer = Customer::factory()->create();
    postJson("/api/framework/customers/{$customer->id}/visits", aVisit(['minutes' => 1]), tokenOf(somebody(Role::Technician), 'customers:write'))
        ->assertCreated()->assertJsonPath('data.minutes', 60);
});

it('plans two visits at once for two technicians, and not for one', function () {
    $technician = somebody(Role::Technician);
    plannedBy($technician);
    $customer = Customer::factory()->create();
    $overlaps = aVisit(['starts_at' => '2027-03-01T09:59:00Z', 'ends_at' => '2027-03-01T11:00:00Z']);

    postJson("/api/framework/customers/{$customer->id}/visits", $overlaps, tokenOf($technician, 'customers:write'))->assertConflict();
    postJson("/api/framework/customers/{$customer->id}/visits", $overlaps, tokenOf(somebody(Role::Technician), 'customers:write'))->assertCreated();
    postJson("/api/framework/customers/{$customer->id}/visits", aVisit(['starts_at' => '2027-03-01T10:00:00Z', 'ends_at' => '2027-03-01T11:00:00Z']), tokenOf($technician, 'customers:write'))->assertCreated();
});

it('hides the visits to a customer who was deleted', function () {
    $technician = somebody(Role::Technician);
    $visit = plannedBy($technician);
    $visit->customer->delete();

    getJson('/api/framework/visits', tokenOf($technician, 'customers:read'))->assertJsonCount(0, 'data');
    getJson("/api/framework/visits/{$visit->id}", tokenOf($technician, 'customers:read'))->assertGone();
    deleteJson("/api/framework/visits/{$visit->id}", headers: tokenOf($technician, 'customers:write'))->assertGone();
    postJson("/api/framework/customers/{$visit->customer_id}/visits", aVisit(), tokenOf($technician, 'customers:write'))->assertNotFound();
    expect(getJson('/api/framework/calendar.ics', basic($technician->email))->assertOk()->getContent())->not->toContain('VEVENT');
});

it('lets nobody cancel the visit of somebody else, except an administrator', function () {
    $visit = plannedBy(somebody(Role::Technician));

    deleteJson("/api/framework/visits/{$visit->id}", headers: tokenOf(somebody(Role::Technician), 'customers:write'))->assertForbidden();
    deleteJson("/api/framework/visits/{$visit->id}", headers: tokenOf(somebody(Role::Technician, admin: true), 'customers:write'))->assertNoContent();
});

it('says how a visit went once it began, and only the technician who went there does', function () {
    $visit = plannedBy($technician = somebody(Role::Technician));
    $outcome = ['travel_minutes' => 5, 'summary' => 'Fixed.', 'result' => 'missed', 'technician_id' => 1];

    putJson("/api/framework/visits/{$visit->id}/done", $outcome, tokenOf($technician, 'customers:write'))->assertConflict();
    travelTo('2027-03-01 09:30:00');
    putJson("/api/framework/visits/{$visit->id}/done", $outcome, tokenOf(somebody(Role::Technician), 'customers:write'))->assertForbidden();
    putJson("/api/framework/visits/{$visit->id}/done", $outcome, tokenOf($technician, 'customers:write'))->assertOk()
        ->assertJsonPath('data.result', 'done')->assertJsonPath('data.outcome', ['travel_minutes' => 5, 'summary' => 'Fixed.']);
    expect($visit->refresh()->technician_id)->toBe($technician->id)->and($visit->outcome)->toBe(['travel_minutes' => 5, 'summary' => 'Fixed.']);
});

it('answers an outcome of any shape with a 422', function (mixed $value) {
    Exceptions::fake();
    $visit = plannedBy($technician = somebody(Role::Technician));
    travelTo('2027-03-01 09:30:00');
    foreach (['done', 'missed'] as $result) {
        putJson("/api/framework/visits/{$visit->id}/{$result}", ['travel_minutes' => $value, 'summary' => $value, 'reason' => $value], tokenOf($technician, 'customers:write'))->assertUnprocessable();
    }
    Exceptions::assertNothingReported();
})->with([[[]], [['a' => 1]], 'x', -1, null, true]);

it('includes only what is offered', function (string $query) {
    Exceptions::fake();
    $visit = plannedBy($technician = somebody(Role::Technician));
    $visit->customer->update(['internal_notes' => 'secret']);

    foreach (['', "/{$visit->id}"] as $path) {
        $answer = getJson("/api/framework/visits{$path}?{$query}", tokenOf($technician, 'customers:read'))->assertOk()->getContent();
        expect($answer)->not->toContain('secret', $technician->email, 'password');
    }
    Exceptions::assertNothingReported();
})->with(['include=*', 'include=customer.*,technician.email', 'include[]=customer', 'include={', 'include=customer.{', 'only=customer.internal_notes', 'except=id', 'exclude=customer']);

it('refuses a list in a list wherever laravel-data writes the answer', function (string $name) {
    $technician = somebody(Role::Technician);
    getJson("/api/framework/visits?{$name}[][]=id", tokenOf($technician, 'customers:read'))->assertBadRequest();
    getJson("/api/profile?{$name}[][]=id", tokenOf($technician, 'account'))->assertBadRequest();
    getJson("/api/profile?{$name}=", tokenOf($technician, 'account'))->assertOk();
})->with(['include', 'exclude', 'only', 'except']);

it('gives the calendar only to a technician who has nothing but a password', function () {
    $technician = somebody(Role::Technician);
    plannedBy($technician);
    plannedBy(somebody(Role::Technician));

    $calendar = getJson('/api/framework/calendar.ics', basic($technician->email))->assertOk()->assertCookieMissing('helpdesk_session')->getContent();
    expect(substr_count((string) $calendar, 'BEGIN:VEVENT'))->toBe(1);

    getJson('/api/framework/calendar.ics', basic(somebody(Role::Agent)->email))->assertUnauthorized()->assertHeader('WWW-Authenticate', 'Basic');
    $technician->forceFill(['suspended_at' => now()])->save();
    getJson('/api/framework/calendar.ics', basic($technician->email))->assertUnauthorized();
    $technician->forceFill(['suspended_at' => null, 'two_factor' => ['secret' => 'ABCDEFGHIJKLMNOP', 'last_step' => 0, 'recovery_codes' => []]])->save();
    getJson('/api/framework/calendar.ics', basic($technician->email))->assertUnauthorized();
});

it('counts the guesses at a password together, by HTTP Basic too', function () {
    $technician = somebody(Role::Technician);
    foreach ([1, 2, 3] as $guess) {
        getJson('/api/framework/calendar.ics', basic($technician->email, "guess {$guess}"))->assertUnauthorized();
    }

    getJson('/api/framework/calendar.ics', basic($technician->email))->assertTooManyRequests();
    postJson('/api/tokens', ['email' => $technician->email, 'password' => 'password', 'device' => 'x'])->assertTooManyRequests();
});

it('reads any HTTP Basic without an error of ours', function (string $credentials) {
    Exceptions::fake();
    getJson('/api/framework/calendar.ics', ['Authorization' => "Basic {$credentials}"])->assertUnauthorized();
    Exceptions::assertNothingReported();
})->with(['', '%%%', base64_encode('nobody'), base64_encode("\xff\xfe:\xff"), base64_encode(":\0"), base64_encode("a@example.com:\0")]);

it('writes no line of the calendar that a name brought along', function () {
    $technician = somebody(Role::Technician);
    plannedBy($technician, Customer::factory()->create(['name' => "Acme\r\nEND:VEVENT\r\nATTACH:https://evil.example.com; é".str_repeat('é', 60)]));

    $lines = explode("\r\n", (string) getJson('/api/framework/calendar.ics', basic($technician->email))->assertOk()->getContent());
    expect(array_any($lines, fn (string $line) => str_starts_with($line, 'ATTACH') || strlen($line) > 75))->toBeFalse()
        ->and(array_count_values($lines)['END:VEVENT'])->toBe(1)
        ->and(mb_check_encoding(implode('', $lines), 'UTF-8'))->toBeTrue();
});
