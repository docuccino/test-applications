<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use App\Models\SparePart;
use App\Models\User;
use App\Models\WorkOrder;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Exceptions;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;
use function Pest\Laravel\travel;

/** @param array<string, mixed> $fields */
function workOrder(array $fields = []): WorkOrder
{
    $order = new WorkOrder(['way' => 'in_house', 'price_limit' => 100, 'contact' => ['phone' => '+31201234567']]);
    $order->device()->associate(Device::factory()->create())->forceFill($fields)->save();

    return $order->refresh();
}

/** @return array<string, string> */
function technician(?User $user = null): array
{
    return tokenOf($user ?? somebody(Role::Technician), 'devices:write');
}

it('takes only the fields that it knows', function () {
    $device = Device::factory()->create();
    $other = Device::factory()->create();
    $body = ['way' => 'in_house', 'warranty' => false, 'price_limit' => 100, 'contact' => ['email' => 'lee@example.com'], 'code' => 'AAAABBBBCCCC', 'state' => 'finished', 'device_id' => $other->id, 'technician_id' => 1, 'self_test' => ['passed' => true]];

    postJson("/api/framework/devices/{$device->id}/work-orders", $body, technician())->assertCreated()
        ->assertJson(['device_id' => $device->id, 'state' => 'waiting', 'self_test' => null]);
    $order = WorkOrder::query()->sole();
    expect($order->code)->not->toBe('AAAABBBBCCCC')->and($order->technician_id)->toBeNull();
});

it('answers a body of any shape with a 422', function (mixed $value) {
    Exceptions::fake();
    $order = workOrder();
    $fields = ['way', 'courier', 'collect_on', 'battery_removed', 'warranty', 'warranty_number', 'price_limit', 'contact', 'accessories', 'parts'];
    $technician = technician();

    postJson("/api/framework/devices/{$order->device_id}/work-orders", array_fill_keys($fields, $value), $technician)->assertUnprocessable();
    postJson("/api/framework/devices/{$order->device_id}/work-orders", ['parts' => [$value, ['number' => $value, 'quantity' => $value]], 'contact' => ['email' => $value, 'phone' => $value], 'accessories' => [$value]], $technician)->assertUnprocessable();
    putJson("/api/framework/work-orders/{$order->id}/self-test", ['finished_at' => $value, 'passed' => $value, 'checks' => [$value, ['name' => $value]]], $technician)->assertUnprocessable();
    patchJson("/api/framework/work-orders/{$order->id}", ['state' => $value, 'technician_id' => $value], $technician)->assertUnprocessable();
    json('QUERY', '/api/framework/work-orders', ['states' => [$value], 'way' => $value, 'price_from' => $value, 'price_to' => $value], $technician)->assertUnprocessable();
    Exceptions::assertNothingReported();
})->with([[[]], [[[]]], [['a' => ['b' => 1]]], 'x', -1, 1.5, ['99999999999999999999999']]);

it('leaves the repair of somebody else alone', function () {
    $order = workOrder(['technician_id' => somebody(Role::Technician)->id]);

    patchJson("/api/framework/work-orders/{$order->id}", ['state' => 'finished'], technician())->assertForbidden();
    putJson("/api/framework/work-orders/{$order->id}/self-test", ['finished_at' => '2026-12-01T09:00:00Z', 'passed' => true, 'checks' => [['name' => 'power', 'passed' => true]]], technician())->assertForbidden();
    deleteJson("/api/framework/work-orders/{$order->id}", [], technician())->assertForbidden();
    expect($order->refresh()->state->value)->toBe('waiting')->and($order->self_test)->toBeNull();

    deleteJson("/api/framework/work-orders/{$order->id}", [], technician(somebody(Role::Technician, admin: true)))->assertNoContent();
});

it('gives a repair only to a technician who can do it', function (Role $role, bool $suspended) {
    $user = User::factory()->create(['role' => $role, 'suspended_at' => $suspended ? now() : null]);

    patchJson('/api/framework/work-orders/'.workOrder()->id, ['technician_id' => $user->id], technician())->assertUnprocessable();
})->with([[Role::Agent, false], [Role::Customer, false], [Role::Technician, true]]);

it('keeps only what the schema has', function () {
    $order = workOrder();
    $test = ['finished_at' => '2026-12-01T09:00:00Z', 'passed' => true, 'checks' => [['name' => 'power', 'passed' => true]]];

    putJson("/api/framework/work-orders/{$order->id}/self-test", [...$test, 'note' => 'x', 'checks' => [[...$test['checks'][0], 'secret' => 'x']]], technician())->assertOk()->assertJsonPath('self_test', $test);
});

it('counts only the codes that are wrong', function () {
    $order = workOrder();
    foreach (range(1, 30) as $ignored) {
        getJson("/api/framework/work-orders/track/{$order->code}")->assertOk()->assertExactJson(['state' => 'waiting', 'device' => $order->device->kind, 'finished_at' => null])->assertHeader('Cache-Control', 'no-store, private');
    }
    foreach (range(1, 10) as $ignored) {
        getJson('/api/framework/work-orders/track/AAAA-AAAA-AAAA')->assertNotFound();
    }
    getJson('/api/framework/work-orders/track/AAAA-AAAA-AAAA')->assertTooManyRequests();
    getJson("/api/framework/work-orders/track/{$order->code}")->assertTooManyRequests();
    travel(61)->seconds();
    getJson("/api/framework/work-orders/track/{$order->code}")->assertOk();
});

it('searches without a change, and only for the staff', function () {
    $order = workOrder();

    json('QUERY', '/api/framework/work-orders', ['states' => ['waiting']], tokenOf(somebody(), 'devices:read'))->assertOk()->assertJsonPath('0.id', $order->id);
    json('QUERY', '/api/framework/work-orders', ['states' => ['finished']], tokenOf(somebody(), 'devices:read'))->assertOk()->assertExactJson([]);
    json('QUERY', '/api/framework/work-orders', [], tokenOf(somebody(Role::Customer), 'devices:read'))->assertForbidden();
});

function sparePart(string $number, int $stock): SparePart
{
    $part = new SparePart(['number' => $number, 'name' => 'Fan', 'price' => '9.50', 'purchase_price' => '4']);
    $part->forceFill(['stock' => $stock])->save();

    return $part;
}

/**
 * @param  array<string, int>  $parts
 * @return array<string, mixed>
 */
function repairWith(array $parts, int $limit = 100000): array
{
    return [
        'way' => 'in_house', 'warranty' => false, 'price_limit' => $limit, 'contact' => ['email' => 'lee@example.com'],
        'parts' => array_map(fn (string $number, int $quantity) => ['number' => $number, 'quantity' => $quantity], array_keys($parts), $parts),
    ];
}

it('takes the parts of a repair from the stock, all of them or none', function () {
    [$fan, $lamp] = [sparePart('FAN', 3), sparePart('LAMP', 1)];
    $path = '/api/framework/devices/'.Device::factory()->create()->id.'/work-orders';
    $technician = technician();

    postJson($path, repairWith(['FAN' => 2, 'LAMP' => 2]), $technician)->assertConflict();
    expect([$fan->refresh()->stock, $lamp->refresh()->stock, WorkOrder::query()->count()])->toBe([3, 1, 0]);

    postJson($path, repairWith(['LAMP' => 1, 'FAN' => 2]), $technician)->assertCreated()
        ->assertJsonPath('parts.0', ['number' => 'FAN', 'name' => 'Fan', 'quantity' => 2, 'price' => 950]);
    expect([$fan->refresh()->stock, $lamp->refresh()->stock])->toBe([1, 0]);

    postJson($path, repairWith(['FAN' => 1], limit: 949), $technician)->assertUnprocessable()->assertJsonValidationErrorFor('parts');
    postJson($path, repairWith(['NONE' => 1]), $technician)->assertUnprocessable()->assertJsonValidationErrorFor('parts.0.number');
});

it('gives the last part to one of two repairs that ask at once', function () {
    $fan = sparePart('FAN', 1);
    // Another repair takes it after this one has read that it is there.
    $taken = false;
    SparePart::retrieved(function (SparePart $part) use (&$taken) {
        if (! $taken && DB::transactionLevel() > 1) {
            $taken = true;
            DB::table('spare_parts')->update(['stock' => 0]);
        }
    });

    postJson('/api/framework/devices/'.Device::factory()->create()->id.'/work-orders', repairWith(['FAN' => 1]), technician())->assertConflict();
    expect($taken)->toBeTrue()->and(WorkOrder::query()->count())->toBe(0);
});

it('puts the parts back when a repair was a mistake, and not when it is over', function (string $state, int $stock) {
    $fan = sparePart('FAN', 0);
    $order = workOrder(['state' => $state, 'parts' => [['number' => 'FAN', 'name' => 'Fan', 'quantity' => 2, 'price' => 950]]]);

    deleteJson("/api/framework/work-orders/{$order->id}", [], technician(somebody(Role::Technician, admin: true)))->assertNoContent();
    expect($fan->refresh()->stock)->toBe($stock);
})->with([['waiting', 2], ['finished', 0]]);

it('searches by either price alone', function () {
    $order = workOrder();
    foreach ([['price_to' => 100], ['price_from' => 100], ['price_from' => 99, 'price_to' => 100]] as $prices) {
        json('QUERY', '/api/framework/work-orders', $prices, technician())->assertOk()->assertJsonPath('0.id', $order->id);
    }
    json('QUERY', '/api/framework/work-orders', ['price_to' => 99], technician())->assertOk()->assertExactJson([]);
    json('QUERY', '/api/framework/work-orders', ['price_from' => 100, 'price_to' => 100], technician())->assertUnprocessable();
});
