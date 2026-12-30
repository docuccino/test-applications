<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Says in each answer of the first version since when it is old, when it ends, and what comes after it.
 */
final class Deprecated
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $response = $next($request);
        $response->headers->set('Deprecation', '@1780272000');
        $response->headers->set('Sunset', 'Tue, 01 Jun 2027 00:00:00 GMT');
        $response->headers->set('Link', '</api/v2/devices>; rel="successor-version"', false);

        return $response;
    }
}
