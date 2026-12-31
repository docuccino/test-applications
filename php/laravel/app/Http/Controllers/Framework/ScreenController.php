<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Data\UserData;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use stdClass;

/**
 * For the screens at the service desks. They are small programs, so what they send is plain.
 */
final class ScreenController
{
    public function show(#[CurrentUser] User $account): UserData
    {
        return UserData::from($account);
    }

    /**
     * Anybody gets a greeting, and a screen gets its own.
     */
    public function greeting(#[CurrentUser('screen')] ?User $account): Response
    {
        return response($account === null ? 'Welcome' : "Welcome back, {$account->name}")->header('Content-Type', 'text/plain');
    }

    /**
     * What a screen measured, by any name. An old one sends nothing, with a POST.
     */
    public function heartbeat(Request $request, string $screen): JsonResponse|Response
    {
        if ($request->isMethod('POST')) {
            return response()->noContent()->header('Warning', '299 - "use PUT"');
        }
        $readings = json_decode($request->getContent());
        abort_unless($readings instanceof stdClass && array_all((array) $readings, fn (mixed $value) => is_int($value) || is_float($value)), 400, 'Send an object of numbers.');
        // PHP reads a number that is too large as infinite, and cannot write that as JSON.
        abort_unless(array_all((array) $readings, fn (mixed $value) => ! is_float($value) || is_finite($value)), 422, 'A number is too large.');

        return response()->json(['screen' => $screen, 'readings' => count((array) $readings), 'uptime' => $readings->uptime ?? null]);
    }

    /**
     * Says what arrived, so that somebody who puts up a screen can see what the network on site makes of a request.
     *
     * @return array<string, string|int|bool|null>
     */
    public function mirror(Request $request): array
    {
        $body = $request->getContent();

        return [
            'method' => $request->method(),
            'start' => mb_scrub(substr($body, 0, 16)),
            'size' => strlen($body),
            'ip' => $request->ip(),
            'ajax' => $request->ajax(),
        ];
    }

    /**
     * Counts the bytes of a picture that a screen shows, to compare them with ours.
     */
    public function checksum(Request $request): Response
    {
        return response()->noContent(202)->header('X-Received-Bytes', (string) strlen($request->getContent()));
    }
}
