<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;

use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\post;

beforeEach(fn () => Storage::fake('local'));

it('is only for staff to see, and for technicians to change', function () {
    $device = Device::factory()->create();
    $path = "/api/v2/devices/{$device->id}/photo";

    getJson($path)->assertUnauthorized();
    foreach ([$path, "{$path}/original"] as $one) {
        getJson($one, tokenOf(somebody(Role::Customer), '*'))->assertForbidden();
        getJson($one, tokenOf(somebody(), 'tickets:read'))->assertForbidden();
    }
    post($path, ['photo' => UploadedFile::fake()->image('a.png')], tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertForbidden();
    Storage::disk('local')->assertDirectoryEmpty('/');
});

it('names a photograph itself, by what is in it', function () {
    $device = Device::factory()->create(['serial_number' => '2026.P1']);
    $photo = upload('../../public/photo.html', UploadedFile::fake()->image('a.png')->getContent());
    post("/api/v2/devices/{$device->id}/photo", ['photo' => $photo], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertCreated();
    $files = Storage::disk('local')->allFiles();
    expect($files)->toHaveCount(1)->and($files[0])->toMatch('/^devices\/\w{40}\.png\z/');
});

it('refuses what is no picture, or one that runs scripts', function (string $name, string $content) {
    $device = Device::factory()->create();
    post("/api/v2/devices/{$device->id}/photo", ['photo' => upload($name, $content)], tokenOf(somebody(Role::Technician), 'devices:write') + ['Accept' => 'application/json'])
        ->assertUnprocessable()->assertJsonValidationErrors('photo');
    Storage::disk('local')->assertDirectoryEmpty('/');
})->with([
    ['a.png', '<?php echo 1;'], ['a.php', "\x89PNG\r\n\x1a\n"], ['a.png', '<html><script>alert(1)</script></html>'],
    ['a.svg', '<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>'],
]);

it('sends a photograph so that a browser runs nothing in it', function () {
    $device = Device::factory()->create();
    $path = "/api/v2/devices/{$device->id}/photo";
    post($path, ['photo' => UploadedFile::fake()->image('a.png')], tokenOf(somebody(Role::Technician), 'devices:write'))->assertCreated();
    app('auth')->forgetGuards();

    foreach ([$path, "{$path}/original"] as $one) {
        $answer = get($one, tokenOf(somebody(), 'devices:read'))->assertOk()->assertHeader('Content-Security-Policy', "sandbox; default-src 'none'");
        expect($answer->headers->hasCacheControlDirective('private'))->toBeTrue();
    }
    foreach (['bytes=99999-', 'bytes=999999999999999999999999-'] as $range) {
        getJson($path, tokenOf(somebody(), 'devices:read') + ['Range' => $range])->assertStatus(416);
    }
});

it('finds no floor outside its folder', function (string $floor) {
    getJson("/api/v2/floors/{$floor}")->assertNotFound();
})->with(['..%2F..%2F.env', '1.svg', '%2e%2e', '٣']);
