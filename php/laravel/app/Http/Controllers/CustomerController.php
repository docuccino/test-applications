<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\SaveCustomerRequest;
use App\Http\Resources\CustomerResource;
use App\Models\Customer;
use App\Models\User;
use App\Queries\CustomerQuery;
use App\Support\Taken;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\Pagination\LengthAwarePaginator;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;

final class CustomerController
{
    /**
     * The customers by name. What can be included depends on what the token may read.
     *
     * @return LengthAwarePaginator<int, CustomerResource>
     */
    public function index(#[CurrentUser] User $user): LengthAwarePaginator
    {
        return CustomerQuery::whatMayRead($user)
            ->paginate(20)
            ->withQueryString()
            ->through(fn (Customer $customer) => new CustomerResource($customer));
    }

    public function show(#[CurrentUser] User $user, Customer $customer): CustomerResource
    {
        if ($user->mayRead('tickets')) {
            $customer->loadCount('tickets')->load('latestTicket');
        }

        return new CustomerResource($customer);
    }

    public function store(SaveCustomerRequest $request): JsonResponse
    {
        $customer = Taken::orWrite('email', fn () => Customer::query()->create($request->columns()))->refresh();

        return (new CustomerResource($customer))->response()->header('Location', route('customers.show', $customer));
    }

    public function update(SaveCustomerRequest $request, Customer $customer): CustomerResource
    {
        Taken::orWrite('email', fn () => $customer->update($request->columns()));

        return new CustomerResource($customer);
    }

    /**
     * Hide a customer whose questions are all answered. The old tickets and invoices still show who it was.
     */
    public function destroy(Customer $customer): JsonResponse|Response
    {
        $open = DB::transaction(function () use ($customer) {
            // Nobody can open a ticket from here on. See OpenTicket.
            $customer = Customer::query()->lockForUpdate()->findOrFail($customer->id);
            $open = $customer->tickets()->unfinished()->count();
            if ($open === 0) {
                $customer->delete();
            }

            return $open;
        });

        return $open > 0
            ? response()->json(['message' => 'The customer still has open tickets.', 'open_tickets' => $open], 409)
            : response()->noContent();
    }
}
