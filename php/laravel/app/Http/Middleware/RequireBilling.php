<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use App\Models\Invoice;
use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Gate;
use Symfony\Component\HttpFoundation\Response;

/**
 * Lets in who handles money. Unlike `can:`, it runs before Laravel looks for the invoice, so nobody else can tell
 * which ones there are.
 */
final class RequireBilling
{
    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        Gate::authorize('viewAny', Invoice::class);

        return $next($request);
    }
}
