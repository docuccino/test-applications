<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Exceptions\PostTooLargeException;
use Illuminate\Http\Request;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Arr;
use Symfony\Component\HttpFoundation\Response;

/**
 * Refuses a body that is larger than its route needs. PHP has one limit for all of them, in `post_max_size`.
 */
final class LimitBody
{
    public static function to(int $kilobytes = 0, int $files = 0, int $bytes = 0): string
    {
        return self::class.':'.($kilobytes * 1024 + $bytes).",{$files}";
    }

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next, string $bytes, string $files): Response
    {
        $uploads = array_filter(Arr::flatten($request->allFiles()), fn (mixed $file) => $file instanceof UploadedFile);
        $size = strlen($request->getContent()) + array_sum(array_map(fn (UploadedFile $file) => (int) $file->getSize(), $uploads));
        throw_if(count($uploads) > (int) $files || $size > (int) $bytes, PostTooLargeException::class, 'The POST data is too large.');

        return $next($request);
    }
}
