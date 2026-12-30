<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Article;
use App\Models\Device;
use App\Models\DeviceNetwork;
use App\Models\Maker;
use Illuminate\Support\Facades\Exceptions;

use function Pest\Laravel\getJson;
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

it('keeps the ids of the makers that were looked up', function () {
    Maker::factory()->count(3)->create();
    $token = tokenOf(somebody(), 'devices:read');

    getJson('/api/framework/makers/lookup?ids[]=3&ids[]=1', $token)->assertOk()->assertJsonPath('makers.3.id', 3)->assertJsonPath('makers.1.id', 1)->assertJsonCount(2, 'makers');
});

it('refuses a lookup or a year that makes no sense', function (string $query, int $status) {
    Exceptions::fake();
    Maker::factory()->create();
    getJson("/api/framework/makers{$query}", tokenOf(somebody(), 'devices:read'))->assertStatus($status);
    Exceptions::assertNothingReported();
})->with([
    ['/lookup?ids=1', 422], ['/lookup?ids[][]=1', 422], ['/lookup?ids[]=1%20or%201', 422], ['/lookup?ids[]=99999999999999999999999', 422],
    ['/lookup?'.implode('&', array_fill(0, 51, 'ids[]=1')), 422],
    ['?filter[active_in]=19', 400], ['?filter[active_in]=1990,1991', 200], ['?filter[active_in][]=1990', 200], ['?filter[active_in][][]=1990', 400],
    ['?filter[active_in]=true', 400], ['?filter[active_in]=1990%0A', 200],
]);

it('gives the text of an article only to who may read it', function () {
    $draft = Article::factory()->for($author = somebody(), 'author')->create();

    $status = getJson("/api/framework/articles/{$draft->slug}/text")->status();
    expect($status)->toBe(getJson("/api/articles/{$draft->slug}")->status())->toBeGreaterThan(400);
    getJson("/api/framework/articles/{$draft->slug}/text", tokenOf($author, 'articles:write'))->assertOk()->assertHeader('Content-Type', 'text/markdown; charset=utf-8');
});
