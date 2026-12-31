<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Lets a client name the revision of the second version that it was written for. Without one it gets the latest.
 */
final class PinRevision
{
    private const array REVISIONS = ['2026-11-01', '2026-06-01'];

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $asked = (string) $request->header('Helpdesk-Version');
        abort_unless($asked === '' || in_array($asked, self::REVISIONS, true), 400, __('The version ":version" does not exist.', ['version' => mb_scrub($asked)]));

        $response = $next($request);
        $response->headers->set('Helpdesk-Version', $asked === '' ? self::REVISIONS[0] : $asked);

        return $response;
    }
}
