<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Article;
use App\Models\Attachment;
use App\Models\Comment;
use App\Models\Device;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\post;

beforeEach(function () {
    Storage::fake('local');
    Storage::fake('public');
});

/**
 * @return list<string>
 */
function stored(): array
{
    return [...Storage::disk('local')->allFiles(), ...Storage::disk('public')->allFiles()];
}

it('shows a cover to whoever may read the article', function () {
    $author = somebody();
    $article = Article::factory()->for($author, 'author')->create();
    $path = "/api/articles/{$article->slug}/cover";
    $token = tokenOf($author, 'articles:write');
    post($path, ['alt' => 'An order', 'image' => UploadedFile::fake()->image('a.png')], $token)->assertCreated();
    expect(Storage::disk('public')->allFiles())->toBeEmpty();
    $answer = get($path, $token)->assertOk()->assertHeader('Content-Security-Policy', "sandbox; default-src 'none'");
    expect($answer->headers->hasCacheControlDirective('private'))->toBeTrue();

    $see = function (int $status, array $token = []) use ($path): void {
        app('auth')->forgetGuards();
        getJson($path, $token)->assertStatus($status);
    };
    $see(404);
    $see(404, tokenOf(somebody(Role::Customer), '*'));
    $see(404, tokenOf(somebody(), 'tickets:read'));
    $article->publish();
    $see(200);
    $article->withdraw();
    $see(404);
});

it('keeps one cover, which goes with the article', function () {
    $author = somebody();
    $article = Article::factory()->for($author, 'author')->create();
    $token = tokenOf($author, '*');
    foreach (['a.png', 'b.png'] as $name) {
        post("/api/articles/{$article->slug}/cover", ['alt' => 'An order', 'image' => UploadedFile::fake()->image($name)], $token)->assertCreated();
        expect(stored())->toHaveCount(1)->and(Attachment::query()->count())->toBe(1);
    }

    deleteJson("/api/articles/{$article->slug}", [], $token)->assertNoContent();
    expect(stored())->toBeEmpty()->and(Attachment::query()->count())->toBe(0);
});

it('deletes the files of a comment with it', function () {
    $author = somebody();
    $comment = Comment::factory()->for($author, 'author')->create();
    fileOn($comment);

    deleteJson("/api/comments/{$comment->id}", [], tokenOf($author, '*'))->assertNoContent();
    expect(stored())->toBeEmpty()->and(Attachment::query()->count())->toBe(0);
});

it('leaves no new file of an upload that fails, and keeps the old one', function (string $path, string $field, string $class, string $event) {
    $user = somebody(Role::Technician, admin: true);
    $path = strtr($path, [
        '{ticket}' => (string) Ticket::factory()->create()->id,
        '{article}' => Article::factory()->create()->slug,
        '{device}' => Device::factory()->create()->id,
    ]);
    $token = tokenOf($user, '*');
    $send = fn () => post($path, [
        $field => $field === 'files' ? [UploadedFile::fake()->image('a.png'), UploadedFile::fake()->image('b.png')] : UploadedFile::fake()->image('a.png'),
        'alt' => 'An order',
        'replaces' => '1',
    ], $token);
    $send()->assertCreated();
    $before = stored();
    $class::{$event}(fn () => throw new RuntimeException('The disk of the database is full.'));

    $send()->assertServerError();
    expect($before)->not->toBeEmpty()->and(stored())->toBe($before);
})->with([
    'attachments' => ['/api/tickets/{ticket}/attachments', 'files', Attachment::class, 'created'],
    'a cover' => ['/api/articles/{article}/cover', 'image', Attachment::class, 'created'],
    'an avatar' => ['/api/profile/avatar', 'avatar', User::class, 'updated'],
    'a photograph' => ['/api/v2/devices/{device}/photo', 'photo', Device::class, 'updated'],
]);

it('deletes the photograph of a device with it, and the one before', function () {
    $device = Device::factory()->create();
    $token = tokenOf(somebody(Role::Technician), '*');
    $path = "/api/v2/devices/{$device->id}";
    post("{$path}/photo", ['photo' => UploadedFile::fake()->image('a.png')], $token)->assertCreated();
    post("{$path}/photo", ['photo' => UploadedFile::fake()->image('b.png'), 'replaces' => '1'], $token)->assertCreated();
    expect(stored())->toHaveCount(1);
    post("{$path}/photo", ['photo' => UploadedFile::fake()->image('c.png')], $token + ['Accept' => 'application/json'])->assertUnprocessable();
    expect(stored())->toHaveCount(1);

    deleteJson($path, [], $token)->assertSuccessful();
    expect(stored())->toBeEmpty();
});
