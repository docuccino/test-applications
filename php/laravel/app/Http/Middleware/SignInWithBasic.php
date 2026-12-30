<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use App\Auth\SignIn;
use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Asks for the password with every request, by HTTP Basic. It is for programs that can do nothing else.
 */
final readonly class SignInWithBasic
{
    public function __construct(private SignIn $signIn) {}

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $this->signIn->forThisRequest($request);

        return $next($request);
    }
}
