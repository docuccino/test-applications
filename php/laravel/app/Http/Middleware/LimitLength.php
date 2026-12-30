<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Exceptions\PostTooLargeException;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Refuses a file that is too large before any of it is read. LimitBody reads all of it, which a large one does not fit in
 * the memory for.
 */
final class LimitLength
{
    public static function to(int $megabytes): string
    {
        return self::class.":{$megabytes}";
    }

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next, string $megabytes): Response
    {
        $length = (string) $request->header('Content-Length');
        abort_unless(ctype_digit($length), 411, 'Say how long the file is, in Content-Length.');
        throw_if((int) $length > (int) $megabytes * 1024 * 1024, PostTooLargeException::class, 'The POST data is too large.');

        return $next($request);
    }
}
