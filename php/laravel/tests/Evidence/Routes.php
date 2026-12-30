<?php

declare(strict_types=1);

namespace Tests\Evidence;

use App\Http\Middleware\RequireAdmin;
use App\Http\Middleware\RequireBilling;
use App\Http\Middleware\RequireKey;
use App\Http\Middleware\RequirePartner;
use App\Http\Middleware\RequireScope;
use App\Http\Middleware\RequireSignature;
use App\Http\Middleware\RequireStaff;
use App\Http\Middleware\RequireTechnician;
use App\Http\Middleware\SignInWithBasic;
use Illuminate\Routing\Route;
use Illuminate\Routing\Router as Registrar;
use Illuminate\Support\Facades\Route as Router;
use Illuminate\Support\Str;

/**
 * routes.json: every route, and whom it turns away.
 */
final class Routes
{
    /**
     * @return list<array{methods: list<string>, uri: string, name: string, action: string, middleware: list<string>, refuses: list<array{who: string, status: int}>}>
     */
    public static function all(): array
    {
        return array_map(fn (Route $route) => [
            // None means all of them.
            'methods' => $route->methods() === Registrar::$verbs ? [] : array_values($route->methods()),
            'uri' => '/'.ltrim($route->uri(), '/'),
            'name' => (string) $route->getName(),
            'action' => $route->getActionName(),
            'middleware' => self::middleware($route),
            'refuses' => self::refusals($route),
        ], array_values(Router::getRoutes()->getRoutes()));
    }

    /**
     * @return list<string>
     */
    private static function middleware(Route $route): array
    {
        return array_values(array_filter(Router::gatherRouteMiddleware($route), is_string(...)));
    }

    /**
     * A new middleware that turns people away belongs here.
     *
     * @return list<array{who: string, status: int}>
     */
    private static function refusals(Route $route): array
    {
        if ($route->isFallback) {
            return [['who' => 'everybody', 'status' => 404]];
        }

        $refusals = [];
        // A controller can take a middleware off again with an attribute.
        foreach ($route->gatherMiddleware() as $middleware) {
            $middleware = is_string($middleware) && ! in_array($middleware, $route->excludedMiddleware(), true) ? $middleware : '';
            if (str_starts_with($middleware, 'auth:screen')) {
                $middleware = RequireKey::class;
            }
            $refusals[] = match (Str::before($middleware, ':')) {
                'auth' => ['who' => 'guest', 'status' => 401],
                SignInWithBasic::class => ['who' => 'guest', 'status' => 401],
                RequireKey::class => ['who' => 'without key', 'status' => 401],
                RequirePartner::class => ['who' => 'without key', 'status' => 401],
                'guest' => ['who' => 'signed in', 'status' => 302],
                RequireSignature::class => ['who' => 'without key', 'status' => 401],
                RequireScope::class => ['who' => 'without scopes', 'status' => 403],
                RequireStaff::class => ['who' => 'customer', 'status' => 403],
                RequireTechnician::class => ['who' => 'not technician', 'status' => 403],
                RequireAdmin::class => ['who' => 'not admin', 'status' => 404],
                RequireBilling::class => ['who' => 'not billing', 'status' => 403],
                'throttle' => ['who' => 'too often', 'status' => 429],
                default => null,
            };
        }

        return array_values(array_unique(array_filter($refusals), SORT_REGULAR));
    }
}
