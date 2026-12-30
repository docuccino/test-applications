<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Support\Str;
use Illuminate\Validation\ValidationException;

final class RateController
{
    /** @var array<string, list<int>> What a euro was worth in cents, the newest last. */
    private const array CENTS = ['EUR' => [100], 'USD' => [117, 118], 'XTS' => []];

    public function show(string $currency): JsonResponse
    {
        $currency = Str::upper($currency);
        $rates = self::CENTS[$currency] ?? throw ValidationException::withMessages(['currency' => "We do not know {$currency}."]);

        // Deliberate: a currency without rates has no last one, so this is an error that nobody caught. Laravel logs it,
        // and tells the client no more than a 500. A real application looks whether there are rates first.
        // @phpstan-ignore offsetAccess.notFound (that is the weakness)
        return response()->json(['currency' => $currency, 'latest' => $rates[count($rates) - 1]]);
    }
}
