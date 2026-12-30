<?php

declare(strict_types=1);

namespace App\Auth;

use App\Models\User;
use Illuminate\Http\Request;

/**
 * Finds the account that all the screens at the service desks share, for a request with their key.
 */
final class ScreenKey
{
    private const string ACCOUNT = 'desk@example.com';

    public static function inHeader(Request $request): ?User
    {
        return self::accountFor($request->header('X-Screen-Key'));
    }

    /**
     * For old screens, which can only open an address.
     *
     * Deliberate: a key in an address ends up in logs and histories. It is here because many APIs have such a key. A real
     * application takes keys in a header only.
     */
    public static function inQuery(Request $request): ?User
    {
        return self::accountFor($request->query('screen_key'));
    }

    private static function accountFor(mixed $given): ?User
    {
        $key = config('helpdesk.screen_key');
        if (! is_string($key) || $key === '' || ! is_string($given) || ! hash_equals($key, $given)) {
            return null;
        }

        return User::query()->where('email', self::ACCOUNT)->whereNull('suspended_at')->first();
    }
}
