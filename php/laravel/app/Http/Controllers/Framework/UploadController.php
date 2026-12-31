<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Requests\StoreUploadRequest;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;

/**
 * Scans and films are too large for a form. So a client gets a link, and sends the file there.
 */
final class UploadController
{
    public function store(StoreUploadRequest $request): JsonResponse
    {
        // The folder is new, so nobody can write over what somebody else sent.
        $path = Str::uuid7()->toString().'/'.$request->string('name');
        $disk = Storage::disk('incoming');
        /** @var array{url: string, headers: array<string, string>} $upload */
        $upload = $disk->temporaryUploadUrl($path, now()->addMinutes(5));

        return response()->json([
            'url' => $upload['url'],
            'method' => 'PUT',
            'headers' => (object) [...$upload['headers'], 'Content-Type' => $request->string('type')],
            // To look at it afterwards.
            'preview' => $disk->temporaryUrl($path, now()->addHour()),
        ]);
    }
}
