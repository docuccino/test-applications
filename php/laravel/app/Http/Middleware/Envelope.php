<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Gives a partner its answers the way the partner's own API has them.
 */
final class Envelope
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $response = $next($request);
        if ($response->isEmpty()) {
            return response()->json(['success' => true]);
        }
        if (! $response->isSuccessful()) {
            // What went wrong here is not for others.
            $reason = $response->isServerError() || ! $response instanceof JsonResponse ? 'Server Error' : data_get($response->getData(), 'message');

            return response()->json(['success' => false, 'reason' => $reason], $response->getStatusCode());
        }
        $response->headers->set('X-Partner', 'true');

        return $response;
    }
}
