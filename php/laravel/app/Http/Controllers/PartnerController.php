<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Resources\CreditResource;
use App\Http\Resources\DeviceResource;
use App\Models\Credit;
use App\Models\Device;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;

/**
 * Shows a partner what we look after for it, and nothing else. The first parameter is always the name in the domain.
 */
final class PartnerController
{
    public function hello(string $partner): Response
    {
        return response("Hello {$partner}")->header('Content-Type', 'text/plain');
    }

    /**
     * Beside the device it says whose it is.
     */
    public function device(string $partner, string $device): DeviceResource
    {
        $found = Device::query()->where('partner', $partner)->with('maker')->findOrFail($device);

        return (new DeviceResource($found))->additional(['meta' => ['partner' => $partner]]);
    }

    public function credit(string $partner, string $credit): CreditResource
    {
        return new CreditResource(self::creditOf($partner, $credit));
    }

    /**
     * It says nothing, which the envelope of the partner turns into a success.
     */
    public function closeCredit(string $partner, string $credit): Response
    {
        // Money that comes in at the same time must not disappear, so the database looks at the balance once more.
        $closed = Credit::query()->whereKey(self::creditOf($partner, $credit)->id)->where('balance', '<=', 0)->delete();
        abort_if($closed === 0, 409, 'There is still money on the credit.');

        return response()->noContent();
    }

    public function rate(string $partner, string $currency, RateController $rates): JsonResponse
    {
        return $rates->show($currency);
    }

    private static function creditOf(string $partner, string $credit): Credit
    {
        return Credit::query()->where('partner', $partner)->findOrFail($credit);
    }
}
