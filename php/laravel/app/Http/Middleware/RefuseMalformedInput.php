<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Arr;
use Symfony\Component\HttpFoundation\Response;

/**
 * Says that a query or a body cannot be read.
 *
 * Laravel reads a body that is no JSON as an empty one, and then every field would be missing. It passes on bytes that are
 * no UTF-8, and then an answer that repeats them, as many errors do, cannot be written as JSON.
 */
final class RefuseMalformedInput
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $body = $request->getContent();
        abort_if($request->isJson() && $body !== '' && ! json_validate($body), 400, 'The request body is not valid JSON.');
        abort_unless(mb_check_encoding(serialize($request->query->all()), 'UTF-8'), 400, 'The query string is malformed.');
        // laravel-data reads these for every answer that it writes, and fails at a list in a list.
        foreach (['include', 'exclude', 'only', 'except'] as $name) {
            $names = $request->query->all()[$name] ?? null;
            abort_if(is_array($names) && array_any($names, fn (mixed $one) => is_array($one)), 400, 'The query string is malformed.');
        }
        $names = array_map(fn (mixed $file) => $file instanceof UploadedFile ? $file->getClientOriginalName() : '', Arr::flatten($request->allFiles()));
        abort_unless(mb_check_encoding(serialize([$request->request->all(), $names]), 'UTF-8'), 400, 'The request body is malformed.');

        return $next($request);
    }
}
