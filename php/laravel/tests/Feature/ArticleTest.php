<?php

declare(strict_types=1);

use App\Enums\ArticleStatus;
use App\Enums\Role;
use App\Models\Article;
use App\Models\Category;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

it('shows the author of an article as a name, and nothing else', function () {
    $article = Article::factory()->published()->create();
    $author = $article->author()->firstOrFail();

    $body = (string) getJson("/api/articles/{$article->slug}")->assertOk()->getContent();

    expect($body)->toContain($author->name)
        ->and($body)->not->toContain($author->email, '"role"', '"admin"', 'suspended_at', 'email_verified_at', 'preferences', 'timezone');
});

it('hides a draft from everybody who does not write articles', function () {
    $draft = Article::factory()->create();
    $path = "/api/articles/{$draft->slug}";
    $gone = somebody();
    $token = tokenOf($gone, '*');
    $gone->forceFill(['suspended_at' => now()])->save();

    getJson($path)->assertNotFound();
    getJson($path, $token)->assertNotFound();
    getJson($path, tokenOf(somebody(Role::Customer), '*'))->assertNotFound();
    getJson($path, tokenOf(somebody(), 'devices:read'))->assertNotFound();
    getJson($path, tokenOf(somebody(), 'articles:write'))->assertOk();
});

it('does not list, count or page through a draft', function () {
    $draft = Article::factory()->create();

    getJson('/api/articles?filter[title]='.urlencode($draft->title))->assertJsonCount(0, 'data');
    getJson("/api/categories/{$draft->category_id}/articles")->assertJsonCount(0, 'data');
    getJson('/api/categories')->assertJsonPath('0.articles_count', 0);
});

it('takes no author, status or votes from a form', function () {
    $category = Category::factory()->create();
    $user = somebody();

    postJson('/api/articles', [
        'title' => 'Change your address', 'body' => 'Open your profile and pick another.', 'category_id' => $category->id,
        'user_id' => somebody()->id, 'author_id' => 99, 'status' => 'published', 'helpful_votes' => 1000,
    ], tokenOf($user, 'articles:write'))
        ->assertCreated()->assertJson(['author_id' => $user->id, 'status' => 'draft', 'helpful_votes' => 0]);
});

it('asks for a slug when the title gives none', function () {
    postJson('/api/articles', [
        'title' => '?????', 'body' => 'Open your profile and pick another.', 'category_id' => Category::factory()->create()->id,
    ], tokenOf(somebody(), 'articles:write'))->assertJsonValidationErrorFor('slug');
});

it('lets an administrator change the article of somebody else', function () {
    $article = Article::factory()->create();
    $form = ['title' => 'Change your address', 'body' => 'Open your profile and pick another.', 'category_id' => $article->category_id];

    putJson("/api/articles/{$article->slug}", $form, tokenOf(somebody(Role::Supervisor), '*'))->assertForbidden();
    putJson("/api/articles/{$article->slug}", $form, tokenOf(somebody(admin: true), '*'))->assertOk();
});

it('answers a strange query without an error of its own', function (string $query) {
    Article::factory()->published()->create();

    expect(getJson("/api/articles?{$query}")->getStatusCode())->toBeLessThan(500);
})->with([
    'filter[title][a][b]=c', 'filter[votes][]=1&filter[votes][]=2', 'filter[votes][a][b]=1', 'filter[tag][a][b]=c', 'filter[category][]=1',
    'filter=1', 'sort[]=title', 'sort[a][b]=title', 'include[]=user', 'page[]=2', 'page=-1', 'page=99999999999999999999', 'filter[title]=%25%5C_',
]);

it('keeps the cover of an article from a token that may not write articles', function () {
    $author = somebody();
    $article = Article::factory()->for($author, 'author')->create(['status' => ArticleStatus::Published, 'published_at' => now()->subDay()]);
    $cover = $article->covers()->create(['name' => 'cover.png', 'path' => 'covers/cover.png', 'content_type' => 'image/png', 'size' => 4]);

    deleteJson("/api/attachments/{$cover->id}", [], tokenOf($author, 'tickets:write'))->assertForbidden();
    expect($cover->exists())->toBeTrue();
    app('auth')->forgetGuards();
    deleteJson("/api/attachments/{$cover->id}", [], tokenOf($author, 'tickets:write', 'articles:write'))->assertNoContent();
});

it('gives the text of an article only to who may read it', function () {
    $draft = Article::factory()->for($author = somebody(), 'author')->create();

    $status = getJson("/api/framework/articles/{$draft->slug}/text")->status();
    expect($status)->toBe(getJson("/api/articles/{$draft->slug}")->status())->toBeGreaterThan(400);
    getJson("/api/framework/articles/{$draft->slug}/text", tokenOf($author, 'articles:write'))->assertOk()->assertHeader('Content-Type', 'text/markdown; charset=utf-8');
});
