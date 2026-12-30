<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use App\Models\User;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Turns away users whose account is suspended, also when they still have a token.
 */
final class RequireActive
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $user = $request->user();
        abort_if($user instanceof User && $user->suspended_at !== null, 403, 'Your account has been suspended.');

        return $next($request);
    }
}
