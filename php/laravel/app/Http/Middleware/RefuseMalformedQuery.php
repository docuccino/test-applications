<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Says that a query cannot be read. PHP guesses what a `;` or a `%` in the wrong place means, reads `x[`
 * as another name, and passes on bytes that are no UTF-8, which an answer in JSON cannot repeat.
 */
final class RefuseMalformedQuery
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $query = $request->server->getString('QUERY_STRING');
        abort_if(preg_match('/;|%(?![0-9A-F]{2})/i', $query) === 1 || ! mb_check_encoding(urldecode($query), 'UTF-8'), 400, 'The query string is malformed.');
        foreach (array_diff(explode('&', $query), ['']) as $part) {
            $name = urldecode(explode('=', $part, 2)[0]);
            abort_unless(preg_match('/^[^\[\]]+(\[[^\[\]]*\])*\z/', $name) === 1, 400, 'The query string is malformed.');
        }
        // laravel-data reads these for every answer that it writes, and fails at a list in a list.
        foreach (['include', 'exclude', 'only', 'except'] as $name) {
            $names = $request->query->all()[$name] ?? null;
            abort_if(is_array($names) && array_any($names, fn (mixed $one) => is_array($one)), 400, 'The query string is malformed.');
        }

        return $next($request);
    }
}
