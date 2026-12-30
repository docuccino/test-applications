<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use App\Webhooks\Signature;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Lets in only what the payment provider signed. Without a secret in the settings it lets nothing in.
 */
final class RequireSignature
{
    /** Bytes, more than any event needs. */
    private const int LARGEST = 16 * 1024;

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $body = $request->getContent();
        abort_if(strlen($body) > self::LARGEST, 413, 'The event is too large.');

        $secret = config('helpdesk.payments_secret');
        $signature = (string) $request->header('X-Payment-Signature');
        abort_unless(is_string($secret) && Signature::matches($signature, $secret, $body), 401, 'The signature does not match.');

        return $next($request);
    }
}
