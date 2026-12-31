<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\SavePreferencesRequest;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Cookie;

/**
 * How somebody wants to see the portal. A guest has no account to keep it in, so the browser keeps it.
 */
final class PreferencesController
{
    public const string LANGUAGE = 'helpdesk_language';

    public const string CONTRAST = 'helpdesk_contrast';

    private const array LANGUAGES = ['en', 'nl'];

    private const int YEAR_IN_MINUTES = 365 * 24 * 60;

    public function show(Request $request): JsonResponse|Response
    {
        $language = $request->cookie(self::LANGUAGE);
        // Anybody can write a cookie.
        if (! in_array($language, self::LANGUAGES, true)) {
            return response()->noContent();
        }

        return response()->json(['language' => $language, 'contrast' => $request->cookie(self::CONTRAST) === 'high']);
    }

    /**
     * The language stays for a year. The contrast stays until the browser closes, and a script on the page may read it.
     * Without a contrast it is normal, whatever it was before.
     */
    public function update(SavePreferencesRequest $request): JsonResponse
    {
        /** @var array{language: string, contrast?: string|null} $chosen */
        $chosen = $request->validated();
        $contrast = $chosen['contrast'] ?? 'normal';

        return response()->json(['language' => $chosen['language'], 'contrast' => $contrast])
            ->withCookie(Cookie::make(self::LANGUAGE, $chosen['language'], self::YEAR_IN_MINUTES))
            ->withCookie(Cookie::make(self::CONTRAST, $contrast, path: '/api', httpOnly: false, sameSite: 'strict'));
    }

    /**
     * A browser only forgets a cookie that is named with the path it was set for.
     */
    public function destroy(): Response
    {
        return response()->noContent()
            ->withCookie(Cookie::forget(self::LANGUAGE))
            ->withCookie(Cookie::forget(self::CONTRAST, '/api'));
    }
}
