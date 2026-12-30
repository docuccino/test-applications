<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreAttachmentsRequest;
use App\Http\Resources\AttachmentResource;
use App\Models\Attachment;
use App\Models\Ticket;
use App\Support\StoredFiles;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\Storage;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

final class AttachmentController
{
    /**
     * Hang files on a ticket.
     */
    public function store(StoreAttachmentsRequest $request, Ticket $ticket): JsonResponse
    {
        $files = array_map(fn (UploadedFile $file) => [
            'name' => $file->getClientOriginalName(),
            'path' => $file->store('attachments', 'local') ?: null,
            'content_type' => $file->getMimeType(),
            'size' => $file->getSize(),
        ], $request->uploads());
        $stored = array_filter(array_column($files, 'path'));

        $attachments = StoredFiles::orUndo('local', $stored, function () use ($ticket, $files, $stored) {
            abort_if(count($stored) < count($files), 500);

            return $ticket->attachments()->createMany($files);
        });

        return AttachmentResource::collection($attachments)
            ->additional(['meta' => ['count' => $attachments->count()]])
            ->response()
            ->setStatusCode(201);
    }

    /**
     * Download a file. Somebody else sent it, so a browser must not run what is in it.
     */
    public function show(Attachment $attachment): BinaryFileResponse
    {
        Gate::authorize('view', $attachment);

        return response()->download(Storage::disk('local')->path($attachment->path), $attachment->name, [
            'Content-Security-Policy' => "sandbox; default-src 'none'",
        ])->setPrivate();
    }

    public function destroy(Attachment $attachment): Response
    {
        Gate::authorize('delete', $attachment);
        $attachment->delete();

        return response()->noContent();
    }
}
