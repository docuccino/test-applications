<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Closes the terminals at night.
 */
final class OpenBetween
{
    public static function hours(int $open, int $closed): string
    {
        return self::class.":{$open},{$closed}";
    }

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next, string $open, string $closed): Response
    {
        $hour = now()->hour;
        abort_if($hour < (int) $open || $hour >= (int) $closed, 503, "The terminals open at {$open}:00.", ['Retry-After' => '3600']);

        return $next($request);
    }
}
