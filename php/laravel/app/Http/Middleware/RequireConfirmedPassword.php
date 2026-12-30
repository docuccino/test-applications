<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Auth\Middleware\RequirePassword;

/**
 * Asks for the password again when the last time was too long ago. The session remembers it, so a token cannot do this.
 */
final class RequireConfirmedPassword extends RequirePassword
{
    public function handle($request, Closure $next, $redirectToRoute = null, $passwordTimeoutSeconds = null): mixed
    {
        abort_unless($request->hasSession(), 423, 'Confirm your password in a session first. A token cannot do that.');
        abort_if($this->shouldConfirmPassword($request), 423, 'Password confirmation required.');

        return $next($request);
    }
}
