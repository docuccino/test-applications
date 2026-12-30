<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\SparePart;
use Illuminate\Support\Facades\Exceptions;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;

use function Pest\Laravel\getJson;
use function Pest\Laravel\post;
use function Pest\Laravel\postJson;

const SUPPLY = ['number' => 'PSU-12V', 'name' => 'Power supply', 'price' => '24.95', 'purchase_price' => '11.20'];

it('takes only the fields that it knows, and says who may see what', function () {
    $technician = tokenOf(somebody(Role::Technician), 'devices:write');
    postJson('/api/framework/parts', [...SUPPLY, 'ordered_from' => 'orders@example.com', 'stock' => 99, 'drawing_url' => 'x'], $technician)
        ->assertCreated()->assertJsonPath('stock', 0)->assertJsonMissingPath('purchase_price')->assertJsonMissingPath('ordered_from');

    $part = SparePart::query()->sole();
    foreach (['', "/{$part->id}"] as $path) {
        getJson("/api/framework/parts{$path}", $technician)->assertOk()->assertDontSee('11.20')->assertDontSee('orders@');
    }
    getJson("/api/framework/parts/{$part->id}", tokenOf(somebody(admin: true), 'devices:read'))->assertOk()->assertJsonPath('purchase_price', '11.20');
});

it('refuses a path in place of a drawing', function () {
    postJson('/api/framework/parts', [...SUPPLY, 'drawing' => '../../.env'], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertUnprocessable()->assertJsonValidationErrors('drawing');
});

it('looks into the drawing, and not only at its name', function () {
    Storage::fake('local');
    $technician = tokenOf(somebody(Role::Technician), 'devices:write') + ['Accept' => 'application/json'];

    post('/api/framework/parts', [...SUPPLY, 'drawing' => upload('drawing.pdf', '<script>alert(1)</script>')], $technician)->assertUnprocessable();
    expect(Storage::disk('local')->allFiles())->toBe([]);
});

it('keeps no drawing of a part that it cannot keep', function () {
    Storage::fake('local');
    // Somebody else takes the number after the form has looked.
    SparePart::creating(fn () => SparePart::withoutEvents(fn () => (new SparePart(SUPPLY))->forceFill(['id' => Str::uuid7()])->save()));
    $form = [...SUPPLY, 'drawing' => upload('drawing.pdf', "%PDF-1.4\n")];

    post('/api/framework/parts', $form, tokenOf(somebody(Role::Technician), 'devices:write') + ['Accept' => 'application/json'])->assertUnprocessable()->assertJsonValidationErrors('number');
    expect(Storage::disk('local')->allFiles())->toBe([]);
});

it('answers fields of any shape with a 422', function (mixed $value) {
    Exceptions::fake();
    $technician = tokenOf(somebody(Role::Technician), 'devices:write');
    $part = new SparePart(SUPPLY);
    $part->save();

    postJson('/api/framework/parts', array_fill_keys([...array_keys(SUPPLY), 'ordered_from', 'sold_until', 'drawing'], $value), $technician)->assertUnprocessable();
    postJson('/api/framework/parts', [...SUPPLY, 'number' => 'NEW', 'price' => $value], $technician)->assertUnprocessable();
    postJson("/api/framework/parts/{$part->id}/deliveries", ['quantity' => $value], $technician)->assertUnprocessable();
    Exceptions::assertNothingReported();
})->with([[[]], [[[]]], [['a' => 1]], 'x', -1, '1e3', '5 ', true, null, 1.555, 'NAN', '99999999999999999999']);
