<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;
use Symfony\Component\HttpFoundation\BinaryFileResponse;
use Symfony\Component\HttpFoundation\StreamedResponse;

/**
 * What a caller hears, and its text. They are files on a private disk, next to others.
 */
final class VoiceGuideController
{
    /**
     * Any file of a guide by its path, which may not lead out of the guides.
     */
    public function show(string $path): BinaryFileResponse
    {
        abort_if(array_intersect(explode('/', $path), ['', '.', '..']) !== [], 404);
        abort_if(Str::endsWith(Str::lower($path), '.draft'), 403, "{$path} is not published.");
        $disk = Storage::disk('local');
        abort_unless($disk->fileExists("guides/{$path}"), 404);

        return response()->file($disk->path("guides/{$path}"), ['Content-Security-Policy' => "sandbox; default-src 'none'"]);
    }

    /**
     * The text line by line, or as captions for a player that asks for WebVTT.
     */
    public function transcript(Request $request, string $language): StreamedResponse
    {
        $disk = Storage::disk('local');
        abort_unless($disk->fileExists("transcripts/{$language}.txt"), 404, "There is no transcript in \"{$language}\".");
        $lines = explode("\n", trim((string) $disk->get("transcripts/{$language}.txt")));
        $captions = $request->prefers(['text/plain', 'text/vtt']) === 'text/vtt';

        return response()->stream(function () use ($lines, $captions): void {
            echo $captions ? "WEBVTT\n\n" : '';
            foreach ($lines as $i => $line) {
                echo $i + 1, " {$line}\n";
            }
        }, 200, ['Content-Type' => ($captions ? 'text/vtt' : 'text/plain').'; charset=utf-8']);
    }
}
