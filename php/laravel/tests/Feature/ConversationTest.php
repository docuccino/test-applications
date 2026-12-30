<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Article;
use App\Models\Comment;
use App\Models\Ticket;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;

beforeEach(fn () => Storage::fake('local'));

it('hides what hangs on a deleted ticket', function () {
    $user = somebody(Role::Supervisor, admin: true);
    $ticket = Ticket::factory()->create(['status' => TicketStatus::Resolved]);
    $comment = Comment::factory()->for($ticket)->for($user, 'author')->create();
    $ticket->rating()->create(['score' => 5]);
    $files = [fileOn($ticket), fileOn($comment)];
    $ticket->delete();
    $token = tokenOf($user, '*');

    foreach (['comments', "comments/{$comment->id}", 'rating'] as $path) {
        getJson("/api/tickets/{$ticket->id}/{$path}", $token)->assertNotFound();
    }
    foreach (['comments', 'attachments', 'rating'] as $path) {
        postJson("/api/tickets/{$ticket->id}/{$path}", ['body' => 'Hello', 'score' => 5], $token)->assertNotFound();
    }
    patchJson("/api/comments/{$comment->id}", ['body' => 'Hello'], $token)->assertNotFound();
    deleteJson("/api/comments/{$comment->id}", [], $token)->assertNotFound();
    foreach ($files as $file) {
        getJson("/api/attachments/{$file->id}", $token)->assertNotFound();
        deleteJson("/api/attachments/{$file->id}", [], $token)->assertNotFound();
    }
});

it('does not show the cover of a draft to somebody who does not write articles', function () {
    Storage::fake('local')->put('covers/a.png', 'secret');
    $cover = Article::factory()->create()->cover()->create(['name' => 'Cover', 'path' => 'covers/a.png', 'content_type' => 'image/png', 'size' => 6]);

    getJson("/api/attachments/{$cover->id}", tokenOf(somebody(), 'tickets:read'))->assertNotFound();
    getJson("/api/attachments/{$cover->id}", tokenOf(somebody(), 'tickets:read', 'articles:write'))->assertDownload();
});

it('lets nobody delete a file of a ticket that somebody else handles', function () {
    $ticket = Ticket::factory()->create();
    $ticket->assignee()->associate(somebody())->save();
    $file = fileOn($ticket);

    deleteJson("/api/attachments/{$file->id}", [], tokenOf(somebody(), '*'))->assertForbidden();
    Storage::disk('local')->assertExists($file->path);
    deleteJson("/api/attachments/{$file->id}", [], tokenOf(somebody(Role::Supervisor), '*'))->assertNoContent();
    Storage::disk('local')->assertMissing($file->path);
});

it('takes no author, ticket or path from a form', function () {
    $user = somebody();
    $ticket = Ticket::factory()->create();
    $token = tokenOf($user, 'tickets:write');

    postJson("/api/tickets/{$ticket->id}/comments", ['body' => 'Hello', 'user_id' => 99, 'author_id' => 99, 'ticket_id' => 99, 'id' => 99], $token)
        ->assertCreated()->assertJson(['id' => 1, 'author_id' => $user->id, 'ticket_id' => $ticket->id]);
    patchJson('/api/comments/1', ['user_id' => 99, 'ticket_id' => 99], $token)->assertOk()->assertJson(['author_id' => $user->id, 'ticket_id' => $ticket->id]);
});

it('takes only files of the kinds that it names, and names them itself', function () {
    $ticket = Ticket::factory()->create();
    $token = tokenOf(somebody(), 'tickets:write');
    $send = fn (UploadedFile ...$files) => postJson("/api/tickets/{$ticket->id}/attachments", ['files' => $files], $token);

    // A fake one is of the kind that its name says.
    $real = function (string $name, string $content): UploadedFile {
        file_put_contents($path = (string) tempnam(sys_get_temp_dir(), 'upload'), $content);

        return new UploadedFile($path, $name, test: true);
    };

    $send($real('page.txt', '<!DOCTYPE html><html><script>alert(1)</script></html>'))->assertUnprocessable();
    $send($real('run.txt', '<?php echo 1;'))->assertUnprocessable();
    $send(...array_fill(0, 6, UploadedFile::fake()->image('a.png')))->assertUnprocessable();
    postJson("/api/tickets/{$ticket->id}/attachments", ['files' => ['a text']], $token)->assertUnprocessable();
    expect(Storage::disk('local')->allFiles())->toBe([]);

    $send(UploadedFile::fake()->image('../../up.png'))->assertCreated()->assertJsonPath('data.0.name', 'up.png')->assertJsonMissingPath('data.0.path');
    expect(Storage::disk('local')->allFiles()[0])->toMatch('#^attachments/\w+\.png$#');
});

it('needs a token that writes', function (string $method, string $path) {
    $user = somebody();
    $comment = Comment::factory()->for($user, 'author')->create();
    $file = fileOn($comment->ticket ?? throw new LogicException);

    json($method, strtr($path, ['{ticket}' => $comment->ticket_id, '{comment}' => $comment->id, '{file}' => $file->id]), [], tokenOf($user, 'tickets:read'))
        ->assertForbidden();
})->with([
    ['POST', '/api/tickets/{ticket}/comments'], ['POST', '/api/tickets/{ticket}/attachments'], ['POST', '/api/tickets/{ticket}/rating'],
    ['PATCH', '/api/comments/{comment}'], ['DELETE', '/api/comments/{comment}'], ['DELETE', '/api/attachments/{file}'],
]);
