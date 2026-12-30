<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Support\Facades\Exceptions;
use Illuminate\Support\Facades\Storage;

use function Pest\Laravel\call;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;
use function Pest\Laravel\travelTo;

/** A disk that signs its links, which a fake one does not. */
function incoming(): void
{
    config()->set('filesystems.disks.incoming.root', storage_path('framework/testing/disks/incoming'));
    Storage::forgetDisk('incoming');
    array_map(Storage::disk('incoming')->deleteDirectory(...), Storage::disk('incoming')->directories());
}

/** @param array<string, string> $headers */
function sendFile(string $url, string $content = 'II*', array $headers = []): int
{
    return call('PUT', $url, server: ['HTTP_CONTENT_LENGTH' => (string) strlen($content), 'HTTP_ACCEPT' => 'application/json', ...$headers], content: $content)->status();
}

it('knows no screen without a key in the settings', function (?string $key) {
    User::factory()->create(['email' => 'desk@example.com']);
    config()->set('helpdesk.screen_key', $key);

    getJson('/api/framework/screens/me', ['X-Screen-Key' => ''])->assertUnauthorized();
    getJson('/api/framework/screens/me?screen_key=')->assertUnauthorized();
    getJson('/api/framework/screens/me?screen_key[]=')->assertUnauthorized();
})->with([null, '']);

it('takes the key in the query only where an old screen needs it', function () {
    $account = User::factory()->create(['email' => 'desk@example.com']);
    config()->set('helpdesk.screen_key', 'desk-7');

    getJson('/api/framework/screens/me?screen_key=desk-7')->assertOk();
    app('auth')->forgetGuards();
    putJson('/api/framework/screens/desk7/heartbeat?screen_key=desk-7', ['uptime' => 1])->assertUnauthorized();
    getJson('/api/framework/screens/greeting?screen_key=desk-7')->assertContent('Welcome');

    $account->forceFill(['suspended_at' => now()])->save();
    app('auth')->forgetGuards();
    getJson('/api/framework/screens/me', ['X-Screen-Key' => 'desk-7'])->assertUnauthorized();
    getJson('/api/framework/screens/greeting', ['X-Screen-Key' => 'desk-7'])->assertContent('Welcome');
});

it('does not let the key of a screen in where a token is needed', function () {
    User::factory()->create(['email' => 'desk@example.com', 'role' => Role::Technician]);
    config()->set('helpdesk.screen_key', 'desk-7');

    getJson('/api/tickets', ['X-Screen-Key' => 'desk-7'])->assertUnauthorized();
    getJson('/api/framework/makers?screen_key=desk-7')->assertUnauthorized();
});

it('mirrors bytes that are no text', function () {
    Exceptions::fake();
    call('POST', '/api/framework/screens/mirror', server: ['CONTENT_TYPE' => 'text/plain'], content: "\xff\xfe\0")->assertOk()->assertJsonPath('size', 3);
    Exceptions::assertNothingReported();
});

it('leads nobody out of the voice guides', function (string $path) {
    Exceptions::fake();
    Storage::fake('local');
    Storage::disk('local')->put('guides/en/intro.mp3', 'audio');
    Storage::disk('local')->put('attachments/secret.txt', 'secret');

    expect(getJson("/api/framework/guides/{$path}")->status())->toBe(404);
    Exceptions::assertNothingReported();
})->with([
    '../attachments/secret.txt', 'en/../../attachments/secret.txt', '%2e%2e/attachments/secret.txt', '..%2fattachments%2fsecret.txt', '..%5cattachments%5csecret.txt',
    'en', 'en/', './en/intro.mp3', 'en//intro.mp3', 'en/intro.mp3%00', '/etc/passwd',
]);

it('shows no draft of a voice guide, however it is written', function () {
    Storage::fake('local');
    Storage::disk('local')->put('guides/en/a.draft', 'draft');

    getJson('/api/framework/guides/en/a.draft')->assertForbidden();
    getJson('/api/framework/guides/en/a.DRAFT')->assertForbidden();
});

it('lets a signed link write only its own file, and only for a while', function () {
    incoming();
    $token = tokenOf(somebody(Role::Technician), 'devices:write');
    $url = postJson('/api/framework/uploads', ['name' => 'scan.tif', 'type' => 'image/tiff'], $token)->assertOk()->json('url');
    $preview = postJson('/api/framework/uploads', ['name' => 'scan.tif', 'type' => 'image/tiff'], $token)->json('preview');
    assert(is_string($url) && is_string($preview));

    expect(sendFile(str_replace('scan.tif', 'other.tif', $url)))->toBe(403)
        ->and(sendFile($preview))->toBe(403)
        ->and(sendFile($preview.'&upload=1'))->toBe(403)
        ->and(sendFile($url, headers: ['HTTP_CONTENT_LENGTH' => (string) (513 * 1024 * 1024)]))->toBe(413)
        ->and(sendFile($url, headers: ['HTTP_CONTENT_LENGTH' => '']))->toBe(411)
        ->and(Storage::disk('incoming')->allFiles())->toBe([])
        ->and(sendFile($url))->toBe(204);
    // The link to send a file does not show it.
    getJson($url)->assertForbidden();

    travelTo(now()->addMinutes(6));
    expect(sendFile($url))->toBe(403);
});

it('signs no link for a file of another kind, or in another folder', function (string $name) {
    postJson('/api/framework/uploads', ['name' => $name, 'type' => 'image/tiff'], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertJsonValidationErrorFor('name');
})->with(['../scan.tif', 'a/scan.tif', 'a\\scan.tif', 'scan.php', "scan\0.tif", 'scan.tif.php']);
