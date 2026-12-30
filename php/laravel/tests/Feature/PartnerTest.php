<?php

declare(strict_types=1);

use App\Models\Credit;
use App\Models\Device;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;

const RIVERSIDE = 'http://riverside.partners.example.com/api/partners';

beforeEach(fn () => config()->set('helpdesk.partner_keys', 'riverside:riverside-key,hillside:hillside-key,empty:,half'));

it('lets nobody in without the key of that domain', function (string $partner, ?string $key) {
    getJson("http://{$partner}.partners.example.com/api/partners/hello", $key === null ? [] : ['X-Partner-Key' => $key])->assertUnauthorized();
})->with([
    ['riverside', null], ['riverside', ''], ['riverside', 'hillside-key'], ['riverside', 'riverside-key '.'x'], ['empty', ''], ['half', ''], ['nobody', ''],
    ['riverside', 'riverside:riverside-key'],
]);

it('lets nobody in when there are no keys', function () {
    config()->set('helpdesk.partner_keys', '');
    getJson(RIVERSIDE.'/hello', ['X-Partner-Key' => ''])->assertUnauthorized();
    getJson(RIVERSIDE.'/hello', ['X-Partner-Key' => 'riverside-key'])->assertUnauthorized();
});

it('knows nothing of the things of others', function () {
    $key = ['X-Partner-Key' => 'riverside-key'];
    foreach (['hillside', null] as $owner) {
        $device = Device::factory()->create()->forceFill(['partner' => $owner]);
        $device->save();
        $credit = Credit::factory()->create(['balance' => 0])->forceFill(['partner' => $owner]);
        $credit->save();

        getJson(RIVERSIDE."/devices/{$device->id}", $key)->assertNotFound()->assertExactJson(['message' => 'Not Found']);
        getJson(RIVERSIDE."/credits/{$credit->id}", $key)->assertNotFound()->assertExactJson(['success' => false, 'reason' => 'Not Found']);
        deleteJson(RIVERSIDE."/credits/{$credit->id}", headers: $key)->assertNotFound();
        expect($credit->exists())->toBeTrue();
        // Not with another name in the query either.
        getJson(RIVERSIDE."/credits/{$credit->id}?partner=hillside", $key)->assertNotFound();
    }
});

it('does not say what went wrong here, not even while we look for it', function () {
    config()->set('app.debug', true);

    getJson(RIVERSIDE.'/rates/xts', ['X-Partner-Key' => 'riverside-key'])->assertServerError()->assertExactJson(['success' => false, 'reason' => 'Server Error']);
});

it('keeps a credit that gets money at the same moment', function () {
    $credit = Credit::factory()->create(['balance' => 0])->forceFill(['partner' => 'riverside']);
    $credit->save();
    Credit::retrieved(fn () => Credit::query()->whereKey($credit->id)->toBase()->update(['balance' => 100]));

    deleteJson(RIVERSIDE."/credits/{$credit->id}", headers: ['X-Partner-Key' => 'riverside-key'])->assertConflict();
    expect($credit->exists())->toBeTrue();
});
