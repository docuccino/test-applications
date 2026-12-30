<?php

declare(strict_types=1);

use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireScope;
use Illuminate\Routing\Route;
use Illuminate\Support\Facades\Route as Router;
use Illuminate\Support\Str;

/** The routes that no scope guards, by the reason. */
const NEED_NO_SCOPE = [
    'it is for everybody' => [
        'GET api/version', 'GET api/ping', 'GET api/status', 'GET api/status/{component}', 'GET api/{fallback}',
        'GET api/articles', 'GET api/articles/{article}', 'GET api/articles/{article}/cover', 'POST api/articles/{article}/votes',
        'GET api/categories', 'GET api/categories/{category}/articles', 'GET api/rates/{currency}',
        'GET api/v2/{fallback}', 'OPTIONS api/v2/devices', 'GET api/v2/floors/{floor}',
        'GET api/v2/courses', 'GET api/v2/courses/{course}', 'GET api/v2/courses/{course}/flyer', 'GET api/v2/calendar/{year?}/{month?}',
        'GET api/v2/hours', 'GET api/v2/languages', 'GET api/v2/languages/feed', 'GET api/v2/carrier', 'POST api/v2/feedback',
        'GET api/v2/preferences', 'PUT api/v2/preferences', 'DELETE api/v2/preferences',
        'POST api/v2/bookings', 'GET api/v2/live/slots', 'GET api/v2/live/announcements',
        'GET api/framework/articles/{article}/text', 'GET api/framework/guides/{path}', 'GET api/framework/work-orders/track/{tracked}', 'GET api/framework/transcripts/{language}', 'GET api/framework/screens/greeting', 'GET api/framework/screens/mirror',
    ],
    'it only leads on to another address' => [
        'GET api/v1/routers', 'GET api/v1/courses/{year}',
    ],
    'it asks for the key of a machine' => ['POST api/inbound/emails', 'POST api/terminals/{credit}/charges', 'GET api/legacy/credits/{credit}/balance'],
    'it asks for the key of a screen' => ['GET api/framework/screens/me', 'PUT api/framework/screens/{screen}/heartbeat', 'POST api/framework/screens/checksum'],
    'it asks for a signature' => ['POST api/inbound/payments', 'GET api/v2/bookings/{booking}', 'GET api/v2/bookings/{booking}/pass'],
    'it asks for the password' => ['GET api/framework/calendar.ics', 'POST api/tokens', 'POST api/v2/tokens'],
    'it makes an account' => ['POST api/v2/registrations', 'POST api/framework/registrations'],
    'it is about the token itself' => ['GET api/v2/tokens/current', 'DELETE api/v2/tokens/current'],
    'it asks for the key of a partner' => [
        'GET api/partners/hello', 'GET api/partners/devices/{device}', 'GET api/partners/credits/{credit}', 'DELETE api/partners/credits/{credit}',
        'GET api/partners/rates/{currency}',
    ],
];

it('has a scope for every route, or a reason here', function () {
    $open = array_merge(...array_values(NEED_NO_SCOPE));
    $seen = [];
    foreach (Router::getRoutes()->getRoutes() as $route) {
        /** @var Route $route */
        // Those with a session are in ForgedRequestTest.
        if (! str_starts_with($route->uri(), 'api/')) {
            continue;
        }
        $name = $route->methods()[0].' '.$route->uri();
        $middleware = collect($route->gatherMiddleware());
        if (in_array($name, $open, true)) {
            $seen[] = $name;

            continue;
        }
        expect($middleware->contains(fn (mixed $one) => is_string($one) && Str::startsWith($one, RequireScope::class)))->toBeTrue("{$name} names no scope")
            ->and($middleware)->toContain('auth:sanctum', RequireActive::class);
    }

    expect($seen)->toEqualCanonicalizing($open);
});
