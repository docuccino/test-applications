<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Models\Article;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Response as Answer;

/**
 * An article as one Markdown file, for people who keep a copy.
 */
final class ArticleTextController
{
    public function __invoke(Request $request, Article $article): Response
    {
        Gate::forUser($request->user('sanctum'))->authorize('view', $article);

        return Answer::markdown("# {$article->title}\n\n{$article->body}\n");
    }
}
