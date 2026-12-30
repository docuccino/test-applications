<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Pagination\LengthAwarePaginator;
use Illuminate\Pagination\Paginator;
use Illuminate\Support\Collection;

/**
 * The languages of the voice guides. They are in no table, so the pages are made by hand.
 */
final class LanguageController
{
    private const int PER_PAGE = 2;

    private const array SPOKEN = ['en' => 'English', 'nl' => 'Dutch', 'fr' => 'French', 'ja' => 'Japanese', 'es' => 'Spanish'];

    public function index(): JsonResponse
    {
        $page = LengthAwarePaginator::resolveCurrentPage();
        $languages = self::translated();

        return response()->json(new LengthAwarePaginator(
            $languages->forPage($page, self::PER_PAGE)->values(),
            $languages->count(),
            self::PER_PAGE,
            $page,
            ['path' => LengthAwarePaginator::resolveCurrentPath()],
        ));
    }

    /**
     * The same list, without the number of pages.
     */
    public function feed(): JsonResponse
    {
        $page = Paginator::resolveCurrentPage();

        return response()->json(new Paginator(
            // One more than fits, which tells the paginator that there is a next page.
            self::translated()->slice(($page - 1) * self::PER_PAGE, self::PER_PAGE + 1)->values(),
            self::PER_PAGE,
            $page,
            ['path' => Paginator::resolveCurrentPath()],
        ));
    }

    /**
     * @return Collection<int, array{code: string, name: string}>
     */
    private static function translated(): Collection
    {
        return collect(self::SPOKEN)->map(fn (string $name, string $code) => ['code' => $code, 'name' => trans()->string($name)])->values();
    }
}
