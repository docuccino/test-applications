<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use App\Auth\SignIn;
use App\Models\User;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Signs suspended people out on the way to a page for guests. Otherwise they would be sent to a page that refuses them,
 * and could not sign in as somebody else.
 */
final readonly class SignSuspendedOut
{
    public function __construct(private SignIn $signIn) {}

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $user = $request->user();
        if ($user instanceof User && $user->suspended_at !== null) {
            $this->signIn->leave($request);
        }

        return $next($request);
    }
}
