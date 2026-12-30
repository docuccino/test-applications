<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Article;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;

final class ArticleVoteController
{
    /**
     * Count whether an article helped its reader. Nothing at all counts as no.
     */
    public function store(Request $request, Article $article): JsonResponse
    {
        abort_unless($article->isPublished(), 404);
        $request->validate(['helpful' => ['nullable', 'boolean']]);

        $article->increment($request->boolean('helpful') ? 'helpful_votes' : 'unhelpful_votes');

        return response()->json(['helpful' => $article->helpful_votes, 'other' => $article->unhelpful_votes]);
    }
}
