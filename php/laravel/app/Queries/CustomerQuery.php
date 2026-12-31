<?php

declare(strict_types=1);

namespace App\Queries;

use App\Models\Customer;
use App\Models\Invoice;
use App\Models\User;
use Illuminate\Database\Eloquent\Relations\Relation;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\AllowedInclude;
use Spatie\QueryBuilder\AllowedSort;
use Spatie\QueryBuilder\QueryBuilder;

/**
 * What a client may ask of the list of customers. The relations also have a count and an "exists" each.
 *
 * @extends QueryBuilder<Customer>
 */
final class CustomerQuery extends QueryBuilder
{
    public static function whatMayRead(User $user): self
    {
        $includes = [];
        if ($user->mayRead('tickets')) {
            $includes[] = AllowedInclude::relationship('tickets');
            $includes[] = AllowedInclude::count('ticketsCount');
            $includes[] = AllowedInclude::exists('ticketsExists');
            $includes[] = AllowedInclude::callback('latestTicket', fn (Relation $ticket) => $ticket);
        }
        if ($user->mayRead('billing') && $user->can('viewAny', Invoice::class)) {
            $includes[] = AllowedInclude::relationship('invoices');
            $includes[] = AllowedInclude::count('invoicesCount');
            $includes[] = AllowedInclude::exists('invoicesExists');
            $includes[] = AllowedInclude::exists('hasInvoices', 'invoices');
            $includes[] = AllowedInclude::max('largestInvoice', 'invoices', 'total');
        }

        return self::for(Customer::class)
            ->allowedFields()
            ->allowedFilters(
                AllowedFilter::partial('name'),
                AllowedFilter::exact('email'),
                AllowedFilter::exact('plan'),
                AllowedFilter::exact('country', 'address_country'),
            )
            ->allowedSorts('name', AllowedSort::field('since', 'customer_since'))
            ->allowedIncludes(...$includes)
            ->defaultSort('name');
    }
}
