<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreCreditRequest;
use App\Http\Resources\CreditResource;
use App\Models\Credit;
use Illuminate\Http\Response;

final class CreditController
{
    public function show(Credit $credit): CreditResource
    {
        return new CreditResource($credit);
    }

    public function store(StoreCreditRequest $request): CreditResource
    {
        /** @var array{holder: string, balance?: int|null, expires_on: string} $sent */
        $sent = $request->validated();

        return new CreditResource(Credit::query()->create(['balance' => $sent['balance'] ?? 0] + $sent));
    }

    /**
     * Only an empty credit can go. It is one statement, so nobody can put money on it in between.
     */
    public function destroy(Credit $credit): Response
    {
        $deleted = Credit::query()->whereKey($credit->id)->where('balance', 0)->delete();
        abort_if($deleted === 0, 409, 'There is still money on the credit.');

        return response()->noContent();
    }
}
