<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use App\Enums\Scope;
use App\Models\User;
use Closure;
use Illuminate\Http\Request;
use Illuminate\Routing\Route;
use Symfony\Component\HttpFoundation\Response;

/**
 * Lets a token past that has one of the scopes of a route.
 *
 * The middleware of Sanctum does the same, but its answer does not say which scope is missing.
 */
final class RequireScope
{
    public static function any(Scope ...$scopes): string
    {
        return self::class.':'.implode(',', array_column($scopes, 'value'));
    }

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next, string ...$scopes): Response
    {
        $user = $request->user();
        $allowed = $user instanceof User && array_any($scopes, fn (string $scope) => $user->tokenCan($scope));
        abort_unless($allowed, 403, 'Invalid scope provided.', [
            'WWW-Authenticate' => self::challenge('error="insufficient_scope"', $scopes),
        ]);

        return $next($request);
    }

    /**
     * What a request without a good token has to come back with, as RFC 6750 words it.
     */
    public static function challengeOf(Request $request): string
    {
        $route = $request->route();
        $scopes = [];
        foreach ($route instanceof Route ? $route->gatherMiddleware() : [] as $middleware) {
            if (is_string($middleware) && str_starts_with($middleware, self::class.':')) {
                $scopes = explode(',', substr($middleware, strlen(self::class) + 1));
            }
        }

        return self::challenge($request->bearerToken() === null ? null : 'error="invalid_token"', $scopes);
    }

    /**
     * @param  array<string>  $scopes
     */
    private static function challenge(?string $error, array $scopes): string
    {
        $scope = $scopes === [] ? null : 'scope="'.implode(' ', $scopes).'"';

        return rtrim('Bearer '.implode(', ', array_filter([$error, $scope])));
    }
}
