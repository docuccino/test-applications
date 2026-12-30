<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\ArticleStatus;
use App\Http\Resources\ArticleResource;
use App\Models\Article;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Gate;

/**
 * Whether an article is on the site.
 */
final class PublicationController
{
    public function store(Article $article): ArticleResource
    {
        Gate::authorize('update', $article);
        abort_if($article->status === ArticleStatus::Published, 409, "\"{$article->title}\" is already published.");
        abort_if($article->status === ArticleStatus::Archived, 410, 'Gone');
        $article->publish();

        return new ArticleResource($article);
    }

    public function destroy(Article $article): Response
    {
        Gate::authorize('update', $article);
        $article->withdraw();

        return response()->noContent();
    }
}
