<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Turns away a client that can read none of the kinds of answers that a route has.
 */
final class AcceptOnly
{
    public static function types(string ...$types): string
    {
        return self::class.':'.implode(',', $types);
    }

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next, string ...$types): Response
    {
        if (! $request->accepts($types)) {
            return response()->json(['message' => __('None of the accepted media types is available.'), 'available' => $types], 406);
        }

        return $next($request);
    }
}
