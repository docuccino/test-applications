<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Keeps a file what its name says. The link to send one is signed for a name, and says nothing about what is in the file.
 */
final class CheckFileKind
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        [$type, $start] = match (pathinfo($request->path(), PATHINFO_EXTENSION)) {
            'tif' => ['image/tiff', '/^(II\*\0|MM\0\*)/'],
            'mp4' => ['video/mp4', '/^.{4}ftyp/s'],
            default => abort(404),
        };
        if ($request->isMethod('PUT')) {
            // As a stream, because a film does not fit in the memory.
            abort_unless(preg_match($start, (string) fread($request->getContent(true), 8)) === 1, 415, "This is no {$type}.");

            return $next($request);
        }

        $response = $next($request);
        if ($response->isSuccessful()) {
            // Not what the content looks like, which a browser might run.
            $response->headers->add(['Content-Type' => $type, 'X-Content-Type-Options' => 'nosniff']);
        }

        return $response;
    }
}
