<?php

declare(strict_types=1);

use App\Billing\Problem;
use App\Http\Controllers\PreferencesController;
use App\Http\Middleware\AddServerTiming;
use App\Http\Middleware\Deprecated;
use App\Http\Middleware\LimitBody;
use App\Http\Middleware\Localize;
use App\Http\Middleware\OpenBetween;
use App\Http\Middleware\PinRevision;
use App\Http\Middleware\RefuseMalformedInput;
use App\Http\Middleware\RefuseMalformedQuery;
use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireAdmin;
use App\Http\Middleware\RequireBilling;
use App\Http\Middleware\RequireKey;
use App\Http\Middleware\RequirePartner;
use App\Http\Middleware\RequireScope;
use App\Http\Middleware\RequireSignature;
use App\Http\Middleware\RequireStaff;
use App\Http\Middleware\RequireTechnician;
use App\Http\Middleware\SignSuspendedOut;
use Illuminate\Auth\AuthenticationException;
use Illuminate\Auth\Middleware\RedirectIfAuthenticated;
use Illuminate\Contracts\Auth\Middleware\AuthenticatesRequests;
use Illuminate\Contracts\Cache\LockTimeoutException;
use Illuminate\Database\Eloquent\ModelNotFoundException;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Routing\Exceptions\InvalidSignatureException;
use Illuminate\Routing\Middleware\SubstituteBindings;
use Illuminate\Routing\Middleware\ThrottleRequests;
use Illuminate\Routing\Middleware\ValidateSignature;
use Illuminate\Routing\Route as RoutingRoute;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\Str;
use Laravel\Pennant\Middleware\EnsureFeaturesAreActive;
use Spatie\QueryBuilder\Exceptions\InvalidFieldQuery;
use Spatie\QueryBuilder\Exceptions\InvalidFilterQuery;
use Spatie\QueryBuilder\Exceptions\InvalidIncludeQuery;
use Spatie\QueryBuilder\Exceptions\InvalidQuery;
use Spatie\QueryBuilder\Exceptions\InvalidSortQuery;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpKernel\Exception\HttpException;
use Symfony\Component\HttpKernel\Exception\MethodNotAllowedHttpException;
use Symfony\Component\HttpKernel\Exception\NotFoundHttpException;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(
        web: __DIR__.'/../routes/web.php',
        api: [__DIR__.'/../routes/portal.php', __DIR__.'/../routes/framework.php', __DIR__.'/../routes/api.php'],
        health: '/up',
    )
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->append(AddServerTiming::class);
        $middleware->append(RefuseMalformedQuery::class);

        // The name in a request must be one of ours, because a link in a mail begins with it.
        $middleware->trustHosts(at: fn () => ['^(.+\.)?'.preg_quote(config()->string('helpdesk.partner_domain')).'$']);

        // Our own pages may use the API with their session. A session ends when its password changes.
        $middleware->statefulApi();
        $middleware->authenticateSessions();
        // The API writes these for everybody, so they are not encrypted.
        $middleware->encryptCookies(except: [PreferencesController::LANGUAGE, PreferencesController::CONTRAST]);

        $middleware->api(append: RefuseMalformedInput::class);
        $middleware->web(append: RefuseMalformedInput::class);
        $middleware->appendToPriorityList(SubstituteBindings::class, RefuseMalformedInput::class);

        // Who is asking comes before how often, and before what they ask for. So
        // nobody can tell what there is from the answer of a route that is not theirs.
        foreach ([RequireKey::class, RequireSignature::class, RequirePartner::class, OpenBetween::class, RequireActive::class, RequireStaff::class, RequireAdmin::class, RequireTechnician::class, RequireScope::class, RequireBilling::class, EnsureFeaturesAreActive::class, LimitBody::class] as $check) {
            $middleware->prependToPriorityList(ThrottleRequests::class, $check);
        }
        foreach ([SignSuspendedOut::class, RedirectIfAuthenticated::class] as $check) {
            $middleware->prependToPriorityList(ThrottleRequests::class, $check);
        }
        // A signature that is wrong counts as a guess.
        $middleware->prependToPriorityList(SubstituteBindings::class, ValidateSignature::class);

        // These say something about every answer, also about one that turns somebody away.
        foreach ([Deprecated::class, Localize::class, PinRevision::class] as $mark) {
            $middleware->prependToPriorityList(AuthenticatesRequests::class, $mark);
        }
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->shouldRenderJsonWhen(
            fn (Request $request) => $request->is('api/*', 'auth/*', 'passwords/*') || $request->expectsJson(),
        );

        // The portal says which kind of thing is missing, in the language of the client.
        $exceptions->render(function (NotFoundHttpException $e, Request $request) {
            $missing = $e->getPrevious();
            if (! $request->is('api/v1/*', 'api/v2/*') || ! $missing instanceof ModelNotFoundException) {
                return null;
            }

            return response()->json([
                'error' => 'not_found',
                'message' => __('We could not find that.'),
                'resource' => (new ($missing->getModel()))->getTable(),
            ], 404);
        });

        $exceptions->map(LockTimeoutException::class, fn (LockTimeoutException $e) => new HttpException(423, 'Somebody else is busy with this.', $e));

        // The portal says when it is worth trying again.
        $exceptions->render(fn (HttpException $e, Request $request) => $request->is('api/v1/*', 'api/v2/*') && in_array($e->getStatusCode(), [423, 503], true)
            ? response()->json(['error' => 'try_again', 'message' => $e->getMessage(), 'retry' => true], $e->getStatusCode(), $e->getHeaders())
            : null);

        $exceptions->render(fn (InvalidSignatureException $e, Request $request) => URL::hasCorrectSignature($request, absolute: $request->is('api/*'))
            ? response()->json(['message' => 'This link has expired.'], 403)
            : null);

        // The message of Laravel names the model or the route that was looked for.
        $exceptions->render(function (NotFoundHttpException $e, Request $request) {
            $ours = $request->route() !== null && ! $e->getPrevious() instanceof ModelNotFoundException && $e->getMessage() !== '';

            return $request->is('api/*') ? response()->json(['message' => $ours ? $e->getMessage() : 'Not Found'], 404) : null;
        });

        // That of a method lists the others, which the header Allow does too. Where only a fallback takes the others,
        // there is nothing at all.
        $exceptions->render(function (MethodNotAllowedHttpException $e, Request $request) {
            if (! $request->is('api/*')) {
                return null;
            }
            $exists = array_any(Route::getRoutes()->getRoutes(), fn (RoutingRoute $route) => ! $route->isFallback && $route->matches($request, false));

            return $exists
                ? response()->json(['message' => 'Method Not Allowed'], 405, $e->getHeaders())
                : response()->json(['message' => 'Not Found'], 404);
        });

        $exceptions->render(
            fn (AuthenticationException $e, Request $request) => $request->is('api/*')
                // A screen has a key and no token, so it is not asked for one.
                ? response()->json(['message' => $e->getMessage()], 401, in_array('screen', $e->guards(), true) ? [] : ['WWW-Authenticate' => RequireScope::challengeOf($request)])
                : null,
        );

        $exceptions->render(function (InvalidQuery $e) {
            [$what, $unknown, $allowed] = match (true) {
                $e instanceof InvalidFieldQuery => ['fields', $e->unknownFields, $e->allowedFields->map(fn (mixed $field) => is_string($field) ? Str::after($field, '.') : $field)],
                $e instanceof InvalidFilterQuery => ['filters', $e->unknownFilters, $e->allowedFilters],
                $e instanceof InvalidSortQuery => ['sorts', $e->unknownSorts, $e->allowedSorts],
                $e instanceof InvalidIncludeQuery => ['includes', $e->unknownIncludes, $e->allowedIncludes],
                default => throw $e,
            };

            return response()->json([
                'message' => __("These {$what} are not offered: :names.", ['names' => $unknown->implode(', ')]),
                'allowed' => ($e instanceof InvalidFieldQuery ? $allowed : $allowed->sort())->values(),
            ], 400);
        });

        $exceptions->respond(function (Response $response, Throwable $e, Request $request) {
            // The old terminals cannot read a status, so theirs is in the body.
            if ($request->is('api/legacy/*') && $response instanceof JsonResponse) {
                $response = response()->json([
                    'ok' => false,
                    'code' => $response->getStatusCode(),
                    'error' => data_get($response->getData(), 'message'),
                ]);
            }
            // What a rule says is in the language of the client already. This is what an error says.
            if ($request->is('api/v1/*', 'api/v2/*') && $response instanceof JsonResponse && is_string($message = data_get($data = $response->getData(), 'message'))) {
                $response->setData(data_set($data, 'message', is_string($said = __($message)) ? $said : $message));
            }
            if (Problem::covers($request)) {
                $response = Problem::of($request, $e, $response);
            }
            $response->headers->set('Cache-Control', 'no-store');

            return $response;
        });
    })->create();
