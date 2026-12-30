<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Billing\ChargeCredit;
use App\Http\Requests\StoreChargeRequest;
use App\Http\Resources\CreditChargeResource;
use App\Models\Credit;

final class CreditChargeController
{
    /**
     * Take an amount off a credit. The reference says what it was for, and works once.
     */
    public function store(StoreChargeRequest $request, Credit $credit, ChargeCredit $charge): CreditChargeResource
    {

        return new CreditChargeResource($charge($credit, $request->integer('amount'), $request->string('reference')->toString()));
    }
}
