<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use App\Models\DeviceNetwork;
use Illuminate\Support\Facades\Exceptions;

use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;

it('answers an address of any other shape with a 422', function (mixed $address) {
    Exceptions::fake();
    $device = Device::factory()->create();

    postJson("/api/framework/devices/{$device->id}/network", ['address' => $address], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertUnprocessable()->assertJsonValidationErrorFor('address');
    Exceptions::assertNothingReported();
})->with([[['automatic']], [['a' => ['b' => 1]]], 7, true, 'AUTOMATIC', '192.0.2.1/24', "192.0.2.1\n;", '999.1.1.1']);

it('takes no field that is not its own', function (string $field) {
    $device = Device::factory()->create();
    $device->network()->create(['address' => 'automatic']);

    patchJson("/api/framework/devices/{$device->id}/network", [$field => Device::factory()->create()->id], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertUnprocessable()->assertJsonValidationErrorFor($field);
    expect(DeviceNetwork::query()->sole()->device_id)->toBe($device->id);
})->with(['device_id', 'created_at']);

it('changes only the network of the device in the path', function () {
    [$one, $other] = Device::factory()->count(2)->create();
    $one->network()->create(['address' => 'automatic']);
    $other->network()->create(['address' => 'automatic']);

    patchJson("/api/framework/devices/{$one->id}/network", ['vlan' => 7], tokenOf(somebody(Role::Technician), 'devices:write'))->assertOk();
    expect($other->network()->firstOrFail()->vlan)->toBeNull();
});
