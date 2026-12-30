<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Lets in other systems, which have one key together. Without a key in the settings it lets nobody in.
 */
final class RequireKey
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $given = (string) $request->header('X-Integration-Key');
        if ($given === '') {
            return response()->json(['error' => 'missing_key'], 401);
        }
        $key = config('helpdesk.integration_key');
        if (! is_string($key) || $key === '' || ! hash_equals($key, $given)) {
            return response()->json(['error' => 'wrong_key'], 403);
        }

        return $next($request);
    }
}
