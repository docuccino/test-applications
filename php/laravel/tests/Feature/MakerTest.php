<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use App\Models\Maker;
use Illuminate\Support\Facades\Exceptions;

use function Pest\Laravel\getJson;
use function Pest\Laravel\patchJson;

it('lets only technicians change a maker, with a token for it', function () {
    $maker = Maker::factory()->create(['name' => 'Before']);
    $path = "/api/framework/makers/{$maker->id}";

    patchJson($path, ['name' => 'After'], tokenOf(somebody(), '*'))->assertForbidden();
    patchJson($path, ['name' => 'After'], tokenOf(somebody(Role::Technician), 'devices:read'))->assertForbidden();
    expect($maker->refresh()->name)->toBe('Before');
});

it('leaves a maker that has closed to the administrators', function () {
    $maker = Maker::factory()->create(['name' => 'Before', 'closed_on' => '2020-07-29']);
    $path = "/api/framework/makers/{$maker->id}";

    patchJson($path, ['closed_on' => null], tokenOf(somebody(Role::Technician), 'devices:write'))->assertForbidden();
    expect($maker->refresh()->closed_on)->not->toBeNull();
    patchJson($path, ['closed_on' => null], tokenOf(somebody(Role::Technician, admin: true), 'devices:write'))->assertOk();
    expect($maker->refresh()->closed_on)->toBeNull();
});

it('takes no field of a maker that nobody may set', function () {
    $maker = Maker::factory()->create();
    patchJson("/api/framework/makers/{$maker->id}", ['id' => 99, 'sort_name' => 'x', 'founded_on' => '2000-01-01'], tokenOf(somebody(Role::Technician), 'devices:write'))->assertOk();

    expect($maker->fresh()?->only('id', 'sort_name', 'founded_on'))->toEqual($maker->only('id', 'sort_name', 'founded_on'));
});

it('finds a device only below its own maker', function () {
    $device = Device::factory()->create();
    $other = Maker::factory()->create();
    $token = tokenOf(somebody(), 'devices:read');

    getJson("/api/framework/makers/{$device->maker_id}/devices/{$device->serial_number}", $token)->assertOk();
    getJson("/api/framework/makers/{$other->id}/devices/{$device->serial_number}", $token)->assertNotFound();
    // It has an id too, which is no serial number.
    getJson("/api/framework/makers/{$device->maker_id}/devices/{$device->id}", $token)->assertNotFound();
});

it('survives a query that makes no sense', function (string $query) {
    Exceptions::fake();
    $device = Device::factory()->create();
    $token = tokenOf(somebody(), 'devices:read');
    foreach (['makers', "makers/{$device->maker_id}", 'inventory/devices', "inventory/devices/{$device->id}"] as $path) {
        expect(getJson("/api/framework/{$path}?{$query}", $token)->status())->toBeIn([200, 400], "{$path}?{$query}");
    }
    Exceptions::assertNothingReported();
})->with([
    'include[a]=1', 'include[]=maker&include[][]=x', 'include=maker.devices.maker', 'include=,', 'fields=x', 'fields[devices][]=name', 'fields[devices][a][b]=name',
    'fields[makers]=*', 'filter=x', 'filter[founded]=%3E', 'filter[founded][]=1', 'filter[founded][a][b]=1', 'filter[search][]=a', 'filter[search]=%25', 'filter[name][a]=1',
    'filter[country][]=NL', 'filter[closed_on]=', 'sort[]=name', 'sort=-', 'page=99999999999999999999', 'page[]=1', 'page=-1',
]);
