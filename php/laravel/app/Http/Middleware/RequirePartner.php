<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Lets a partner in on its own domain, with its own key.
 */
final class RequirePartner
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $partner = $request->route('partner');
        $key = is_string($partner) ? self::keys()[$partner] ?? '' : '';
        $given = (string) $request->header('X-Partner-Key');
        abort_unless($key !== '' && hash_equals($key, $given), 401, 'Send your key in the X-Partner-Key header.');

        return $next($request);
    }

    /**
     * @return array<string, string> the key of each partner, by its name
     */
    private static function keys(): array
    {
        $keys = [];
        foreach (explode(',', config()->string('helpdesk.partner_keys')) as $pair) {
            [$partner, $key] = array_pad(explode(':', $pair, 2), 2, '');
            $keys[$partner] = $key;
        }

        return $keys;
    }
}
