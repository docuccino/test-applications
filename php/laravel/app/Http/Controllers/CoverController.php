<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreCoverRequest;
use App\Http\Resources\AttachmentResource;
use App\Models\Article;
use App\Support\StoredFiles;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Storage;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

final class CoverController
{
    /**
     * Give an article the picture at its top.
     */
    public function store(StoreCoverRequest $request, Article $article): AttachmentResource
    {
        $image = $request->file('image') ?? abort(422);
        $path = $image->store('covers', 'local') ?: abort(500);
        $cover = StoredFiles::orUndo('local', [$path], function () use ($request, $article, $image, $path) {
            // A second cover waits here, so that it finds and deletes this one. An article that is gone gets none.
            Article::query()->lockForUpdate()->findOrFail($article->id);
            $article->covers->each->delete();

            return $article->covers()->create([
                'name' => $request->string('alt'),
                'path' => $path,
                'content_type' => $image->getMimeType(),
                'size' => $image->getSize(),
            ]);
        });

        return new AttachmentResource($cover->setRelation('attachable', $article));
    }

    /**
     * Send the cover to everybody who may read the article.
     */
    public function show(Request $request, Article $article): BinaryFileResponse
    {
        Gate::forUser($request->user('sanctum'))->authorize('view', $article);
        $path = $article->cover->path ?? abort(404, 'This article has no cover.');

        return response()
            ->file(Storage::disk('local')->path($path), ['Content-Security-Policy' => "sandbox; default-src 'none'"])
            ->setContentDisposition('inline', basename($path))
            // Not for a cache that others share, because it depends on who asks.
            ->setPrivate()
            ->setMaxAge(3600);
    }
}
