<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use App\Models\Loan;
use App\Models\Maker;
use App\Models\Storeroom;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;

/**
 * @return array<array-key, mixed>
 */
function aDevice(mixed ...$fields): array
{
    return [
        'maker_id' => Maker::factory()->create()->id, 'serial_number' => '2026.N1', 'name' => 'Meeting room router', 'kind' => 'router',
        'height_cm' => 50.5, 'width_cm' => 103, 'replacement_value' => '120.25', ...$fields,
    ];
}

it('lets only technicians change devices, and does not say which there are', function (string $method, string $path) {
    $path = str_replace('{id}', Device::factory()->create()->id, $path);
    foreach ([$path, '/api/v2/devices/00000000-0000-7000-8000-000000000001'] as $one) {
        json($method, $one, [], tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertForbidden()->assertExactJson(['message' => 'Only technicians can do this.']);
        json($method, $one, [], tokenOf(somebody(Role::Technician), 'devices:read'))->assertForbidden();
    }
})->with([['PATCH', '/api/v2/devices/{id}'], ['PUT', '/api/v2/devices/{id}'], ['DELETE', '/api/v2/devices/{id}']]);

it('shows a loan only to a token for loans', function () {
    $loan = Loan::factory()->create();
    $path = "/api/v2/devices/{$loan->device_id}";

    getJson($path, tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonMissingPath('current_loan');
    getJson($path, tokenOf(somebody(), 'devices:read', 'loans'))->assertOk()->assertJsonPath('current_loan.borrower', 'Garden Centre');
});

it('sets only what a form offers', function () {
    $token = tokenOf(somebody(Role::Technician), 'devices:write');
    $id = postJson('/api/v2/devices', aDevice(in_service: true, photo_path: '../.env', partner: 'riverside', id: 'x'), $token)
        ->assertCreated()->assertJsonPath('in_service', false)->json('id');
    assert(is_string($id));
    patchJson("/api/v2/devices/{$id}", ['serial_number' => '2026.X', 'in_service' => true, 'photo_path' => '../.env', 'partner' => 'riverside'], $token)->assertOk();

    expect(Device::query()->findOrFail($id)->only('serial_number', 'in_service', 'photo_path', 'partner'))
        ->toBe(['serial_number' => '2026.N1', 'in_service' => false, 'photo_path' => null, 'partner' => null]);
});

it('refuses a device that makes no sense', function (array $fields, string $error) {
    postJson('/api/v2/devices', aDevice(...$fields), tokenOf(somebody(Role::Technician), 'devices:write'))->assertUnprocessable()->assertJsonValidationErrors($error);
})->with([
    [['maker_id' => [1]], 'maker_id'], [['maker_id' => '1x'], 'maker_id'], [['serial_number' => "2026.N1\n1"], 'serial_number'], [['serial_number' => ['a']], 'serial_number'],
    [['replacement_value' => '-1'], 'replacement_value'], [['replacement_value' => '1e9'], 'replacement_value'], [['colors' => [['#fff']]], 'colors.0'],
    [['kind' => 'phone', 'batch' => ['number' => 1, 'of' => 2, 'x' => 1]], 'batch'], [['kind' => ['router']], 'kind'], [['purchased_on' => ['a']], 'purchased_on'],
    [['leased_from' => 'Riverside Leasing', 'price' => 5], 'price'],
]);

it('counts a loan that has ended for nothing', function () {
    $loan = Loan::factory()->create(['starts_on' => today()->subMonth(), 'due_on' => today()->subDay()]);
    $token = tokenOf(somebody(Role::Technician), '*');

    getJson("/api/v2/devices/{$loan->device_id}", $token)->assertJsonPath('current_loan', null);
    deleteJson("/api/v2/devices/{$loan->device_id}", [], $token)->assertNoContent();
    deleteJson('/api/v2/devices/'.Loan::factory()->create(['due_on' => today()])->device_id, [], $token)->assertConflict();
});

it('begins again when a cursor is damaged', function (string $cursor) {
    Device::factory()->create();
    $cursor = str_starts_with($cursor, '{') ? base64_encode($cursor) : $cursor;
    getJson('/api/v2/devices?cursor='.urlencode($cursor), tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonCount(1, 'data');
    postJson('/api/v2/devices/lookup', ['cursor' => $cursor], tokenOf(somebody(), 'devices:read'))->assertUnprocessable();
})->with(['x', '{"_pointsToNextItems":true}', '{"devices.serial_number":["a"],"_pointsToNextItems":true}', '{"devices.serial_number":"a"}', '{"devices.serial_number":"a","_pointsToNextItems":[1]}']);

it('survives a query of lists', function (string $path) {
    getJson($path.'?kind[]=router&topic[]=a&order[]=a&per_page[]=1&cursor[]=1&in_service[]=1&p[]=1', tokenOf(somebody(), 'devices:read'))->assertOk();
    getJson($path.'?kind[a][b]=router&topic[]=a&per_page[]=1&cursor[]=1&in_service[]=1&p[]=1', tokenOf(somebody(), 'devices:read'))->assertOk();
})->with(['/api/v1/devices', '/api/v2/devices']);

it('looks up a device by a part of its name', function () {
    Device::factory()->create(['name' => 'Router']);
    postJson('/api/v2/devices/lookup', ['terms' => ['back', 'x']], tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonCount(0, 'data');
    postJson('/api/v2/devices/lookup', ['terms' => ['out']], tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonCount(1, 'data')->assertJsonMissingPath('data.0.serial_number');
});

it('does not overwrite what somebody else changed since', function () {
    $device = Device::factory()->create();
    $token = tokenOf(somebody(Role::Technician), 'devices:write');
    $path = "/api/v2/devices/{$device->id}";

    patchJson($path, ['name' => 'Old'], $token + ['If-Unmodified-Since' => now()->subHour()->toRfc7231String()])->assertStatus(412);
    patchJson($path, ['name' => 'New'], $token + ['If-Unmodified-Since' => now()->addSecond()->toRfc7231String()])->assertOk();
    patchJson($path, ['name' => 'Newer'], $token + ['If-Unmodified-Since' => 'whenever'])->assertOk();
});

it('puts a device only in a storeroom that there is', function () {
    $device = Device::factory()->create();
    $token = tokenOf(somebody(Role::Technician), 'devices:write');
    patchJson("/api/v2/devices/{$device->id}", ['storeroom_id' => Storeroom::factory()->create()->id], $token)->assertOk();
    patchJson("/api/v2/devices/{$device->id}", ['storeroom_id' => ['a']], $token)->assertUnprocessable();
});

it('speaks only the languages that it has, and keeps no language for the next request', function () {
    getJson('/api/v2/nothing', ['Accept-Language' => '../../etc'])->assertNotFound()->assertHeader('Content-Language', 'en');
    getJson('/api/v2/nothing', ['Accept-Language' => 'nl'])->assertHeader('Content-Language', 'nl');
    expect(app()->getLocale())->toBe('en');
});

it('says that there is nothing, also to somebody who writes', function (string $path) {
    postJson($path)->assertNotFound()->assertHeaderMissing('Allow');
})->with(['/api/v2/nothing', '/api/nothing']);

it('lends a device from the first day of a loan to the last', function (int $from, int $until, bool $isCurrent, int $status) {
    $device = Device::factory()->create();
    Loan::factory()->for($device)->create(['starts_on' => today()->addDays($from), 'due_on' => today()->addDays($until)]);
    $headers = tokenOf(somebody(Role::Technician), 'devices:read', 'devices:write', 'loans');

    expect(getJson("/api/v2/devices/{$device->id}", $headers)->json('current_loan') !== null)->toBe($isCurrent);
    deleteJson("/api/v2/devices/{$device->id}", [], $headers)->assertStatus($status);
})->with([
    'over' => [-30, -1, false, 204],
    'ends today' => [-30, 0, true, 409],
    'begins today' => [0, 5, true, 409],
    'begins next month' => [30, 60, false, 409],
]);
