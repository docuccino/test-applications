<?php

declare(strict_types=1);

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Illuminate\Support\Traits\Localizable;
use Symfony\Component\HttpFoundation\Response;

/**
 * Answers in the language that the client prefers, of those in `lang/`.
 */
final class Localize
{
    use Localizable;

    private const array LANGUAGES = ['en', 'nl'];

    /**
     * @param  Closure(Request): Response  $next
     */
    public function handle(Request $request, Closure $next): Response
    {
        $language = $request->getPreferredLanguage(self::LANGUAGES) ?? 'en';
        /** @var Response $response */
        $response = $this->withLocale($language, fn () => $next($request));
        $response->headers->set('Content-Language', $language);

        return $response;
    }
}
