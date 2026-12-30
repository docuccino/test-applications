<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreCategoryRequest;
use App\Http\Requests\UpdateCategoryRequest;
use App\Http\Resources\ArticleResource;
use App\Http\Resources\CategoryResource;
use App\Models\Article;
use App\Models\Category;
use App\Support\Cursors;
use App\Support\Taken;
use Illuminate\Contracts\Pagination\CursorPaginator;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Gate;

final class CategoryController
{
    /**
     * The top categories, each with the ones below it.
     */
    public function index(): AnonymousResourceCollection
    {
        return CategoryResource::collection(
            Category::query()
                ->whereNull('parent_id')
                ->with('children')
                ->withCount('publishedArticles as articles_count')
                ->orderBy('position')
                ->orderBy('name')
                ->get(),
        );
    }

    /**
     * What was published in one category, newest first.
     *
     * @return CursorPaginator<int, ArticleResource>
     */
    public function articles(Request $request, Category $category): CursorPaginator
    {
        return $category->publishedArticles()
            ->latest('published_at')
            ->latest('id')
            ->cursorPaginate(20, cursor: Cursors::clean($request->query('cursor'), 'published_at', 'id'))
            ->withQueryString()
            ->through(fn (Article $article) => new ArticleResource($article));
    }

    public function store(StoreCategoryRequest $request): CategoryResource
    {
        return new CategoryResource(Taken::orWrite('name', fn () => Category::query()->create($request->validated())));
    }

    public function update(UpdateCategoryRequest $request, Category $category): CategoryResource
    {
        Taken::orWrite('name', fn () => $category->update($request->validated()));

        return new CategoryResource($category);
    }

    /**
     * Only an empty category can go.
     */
    public function destroy(Category $category): Response
    {
        Gate::authorize('delete', $category);
        $articles = $category->articles()->count();
        abort_if($articles > 0, 409, "Move the {$articles} articles in {$category->name} first.");
        abort_if($category->children()->exists(), 409, "Delete the categories below {$category->name} first.");
        $category->delete();

        return response()->noContent();
    }
}
