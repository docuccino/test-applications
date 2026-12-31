<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\SaveArticleRequest;
use App\Http\Resources\ArticleResource;
use App\Http\Resources\ArticleSummaryResource;
use App\Models\Article;
use App\Models\User;
use App\Support\Taken;
use Closure;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\Pagination\Paginator;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\AllowedSort;
use Spatie\QueryBuilder\Enums\FilterOperator;
use Spatie\QueryBuilder\QueryBuilder;

final class ArticleController
{
    /**
     * The published articles, newest first.
     *
     * @return Paginator<int, ArticleSummaryResource>
     */
    public function index(): Paginator
    {
        return QueryBuilder::for(Article::query()->published()->with('category'))
            ->allowedFields()
            ->allowedFilters(
                AllowedFilter::partial('title'),
                AllowedFilter::exact('category', 'category_id'),
                AllowedFilter::callback('tag', fn (Builder $query, mixed $names) => $query->whereHas('tags', fn (Builder $tags) => $tags->whereIn('name', (array) $names))),
                AllowedFilter::operator('votes', FilterOperator::GREATER_THAN_OR_EQUAL, internalName: 'helpful_votes'),
            )
            ->allowedSorts('title', AllowedSort::field('published', 'published_at'), AllowedSort::field('votes', 'helpful_votes'))
            ->allowedIncludes()
            ->defaultSort(AllowedSort::field('-published', 'published_at'), AllowedSort::field('-id'))
            ->simplePaginate(10)
            ->withQueryString()
            ->through(fn (Article $article) => new ArticleSummaryResource($article));
    }

    /**
     * Guests can read this too, so nobody has checked a token yet.
     */
    public function show(Request $request, Article $article): ArticleResource
    {
        Gate::forUser($request->user('sanctum'))->authorize('view', $article);

        return new ArticleResource($article->load('author', 'category', 'cover', 'tags'));
    }

    public function store(#[CurrentUser] User $user, SaveArticleRequest $request): JsonResponse
    {
        $article = $this->write($request, function () use ($user, $request) {
            $article = $user->articles()->create($request->fields());
            $article->tags()->sync($request->array('tag_ids'));

            return $article;
        });

        return (new ArticleResource($article->load('tags')))->response()->header('Location', route('articles.show', $article));
    }

    public function update(SaveArticleRequest $request, Article $article): ArticleResource
    {
        $this->write($request, function () use ($request, $article) {
            // A second change waits here. It would add the same tags otherwise.
            Article::query()->lockForUpdate()->findOrFail($article->id);
            $article->update($request->fields());
            $article->tags()->sync($request->array('tag_ids'));
        });

        return new ArticleResource($article->load('tags'));
    }

    public function destroy(Article $article): Response
    {
        Gate::authorize('delete', $article);
        DB::transaction(function () use ($article) {
            // It gets no other cover from here on. See CoverController.
            Article::query()->lockForUpdate()->findOrFail($article->id);
            $article->covers->each->delete();
            $article->tags()->detach();
            $article->delete();
        });

        return response()->noContent();
    }

    /**
     * @template T
     *
     * @param  Closure(): T  $write
     * @return T
     */
    private function write(SaveArticleRequest $request, Closure $write): mixed
    {
        return Taken::orWrite('slug', fn () => DB::transaction($write), $request->messages()['slug.unique']);
    }
}
