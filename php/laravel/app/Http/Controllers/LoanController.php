<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreLoanRequest;
use App\Http\Resources\LoanResource;
use App\Models\Device;
use App\Models\Loan;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\DB;

final class LoanController
{
    /**
     * Lend a device to one borrower at a time, and send the client on to the loan.
     */
    public function store(StoreLoanRequest $request): RedirectResponse
    {
        $loan = DB::transaction(function () use ($request) {
            $loan = new Loan($request->safe(['device_id', 'borrower', 'courier_code', 'starts_on', 'due_on']));
            // A second loan of the device waits here for this one.
            $other = Device::query()->lockForUpdate()->findOrFail($loan->device_id)->loans()
                ->whereDate('starts_on', '<=', $loan->due_on->toDateString())
                ->whereDate('due_on', '>=', $loan->starts_on->toDateString())
                ->oldest('starts_on')
                ->first();
            abort_if($other !== null, 409, __('The device is on loan to :borrower until :date.', ['borrower' => $other?->borrower, 'date' => $other?->due_on->toDateString()]));
            $loan->save();

            return $loan;
        });

        return to_route('v2.loans.show', $loan, 303);
    }

    public function show(#[CurrentUser] User $user, Loan $loan): LoanResource
    {
        return new LoanResource($user->mayRead('devices') ? $loan->load('device') : $loan);
    }
}
