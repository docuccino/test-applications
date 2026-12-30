<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Enums\Stage;
use App\Models\Course;
use App\Models\Device;
use App\Models\Loan;
use App\Models\Storeroom;
use App\Models\Topic;
use Illuminate\Support\Facades\Exceptions;
use Laravel\Pennant\Feature;

use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

it('lets only technicians change a storeroom', function () {
    $room = Storeroom::factory()->create();
    foreach ([tokenOf(somebody(Role::Agent), '*'), tokenOf(somebody(Role::Technician), 'devices:read')] as $token) {
        putJson("/api/v2/storerooms/{$room->id}/sensor", [], $token)->assertForbidden();
        patchJson("/api/v2/storerooms/{$room->id}/settings", ['lux' => 20], $token)->assertForbidden();
    }
    getJson('/api/v2/storerooms', tokenOf(somebody(Role::Customer), '*'))->assertForbidden();
});

it('keeps of the settings only what it knows', function () {
    $room = Storeroom::factory()->create();
    $path = "/api/v2/storerooms/{$room->id}/settings";
    $token = tokenOf(somebody(Role::Technician), 'devices:write');

    patchJson($path, ['lux' => 20, 'sensor_address' => 'x', 'name' => 'Mine', 'admin' => true], $token)->assertOk()->assertExactJson(['lux' => 20]);
    foreach ([['lux' => '20'], ['lux' => [20]], ['lux' => 20, 'settings' => ['alarm' => 1, 'x' => 2]], ['lux' => 20, 'label' => ['a']]] as $body) {
        patchJson($path, $body, $token)->assertUnprocessable();
    }
    expect($room->refresh()->name)->not->toBe('Mine');
});

it('refuses a sensor that makes no sense', function (array $fields, string $error) {
    $room = Storeroom::factory()->create();
    putJson("/api/v2/storerooms/{$room->id}/sensor", ['address' => '10.0.0.2', 'gateway' => '10.0.0.1', 'mac' => '00:11:22:33:44:55', 'calibration' => 'AAE=', ...$fields], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertUnprocessable()->assertJsonValidationErrors($error);
})->with([
    [['address' => ['10.0.0.2']], 'address'], [['gateway' => '10.0.0.2'], 'gateway'], [['calibration' => 'not base64!'], 'calibration'], [['calibration' => ['AAE=']], 'calibration'],
    [['extra' => '{'], 'extra'], [['extra' => ['a' => 1]], 'extra'], [['firmware' => '../x'], 'firmware'],
]);

it('hides a course that nobody should hear of yet from a topic', function () {
    $topic = Topic::query()->create(['name' => 'Networks']);
    foreach ([Stage::Draft, Stage::Open] as $stage) {
        $topic->courses()->attach(Course::factory()->create(['stage' => $stage]));
    }
    getJson("/api/v2/topics/{$topic->id}", tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonCount(1, 'courses')->assertJsonPath('courses.0.stage', 'open');
});

it('exports only to staff, and only formulas that are text', function () {
    Device::factory()->create(['name' => '=1+1']);

    get('/api/v2/devices/export', tokenOf(somebody(Role::Customer), '*') + ['Accept' => 'text/csv'])->assertForbidden();
    $csv = get('/api/v2/devices/export', tokenOf(somebody(), 'devices:read') + ['Accept' => 'text/csv'])->assertOk()->streamedContent();
    expect($csv)->toContain("'=1+1");
    get('/api/v2/devices/export', tokenOf(somebody(), 'devices:read') + ['Accept' => 'image/png'])->assertStatus(406);
});

it('lends only to a technician with the scope', function () {
    $loan = Loan::factory()->create();
    foreach ([tokenOf(somebody(Role::Supervisor, admin: true), '*'), tokenOf(somebody(Role::Technician), 'devices:write')] as $token) {
        postJson('/api/v2/loans', [], $token)->assertForbidden();
        getJson("/api/v2/loans/{$loan->id}", $token)->assertForbidden();
    }
    getJson("/api/v2/loans/{$loan->id}", tokenOf(somebody(Role::Technician), 'loans'))->assertOk()->assertJsonMissingPath('device');
});

it('stops lending as soon as somebody is no technician any more', function () {
    $loan = Loan::factory()->create();
    $user = somebody(Role::Technician);
    $token = tokenOf($user, 'loans');
    getJson("/api/v2/loans/{$loan->id}", $token)->assertOk();

    $user->forceFill(['role' => Role::Agent])->save();
    // The next request, which has a memory of its own.
    app('auth')->forgetGuards();
    Feature::flushCache();
    getJson("/api/v2/loans/{$loan->id}", $token)->assertForbidden();
});

it('refuses a loan of lists without a fault', function () {
    Exceptions::fake();
    $names = ['device_id', 'borrower', 'contact', 'courier_code', 'box_number', 'seal', 'starts_on', 'due_on', 'inspect_on', 'insurance', 'excess', 'terms', 'resale'];
    postJson('/api/v2/loans', array_fill_keys($names, [['a']]), tokenOf(somebody(Role::Technician), 'loans'))->assertUnprocessable()->assertJsonValidationErrors($names);
    postJson('/api/v2/loans', ['device_id' => Device::factory()->create(['in_service' => true])->id], tokenOf(somebody(Role::Technician), 'loans'))
        ->assertJsonPath('errors.device_id.0', 'That device cannot leave the helpdesk.');
    Exceptions::assertNothingReported();
});
