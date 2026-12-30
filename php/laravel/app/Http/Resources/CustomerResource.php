<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Casts\PlainDecimal;
use App\Models\Customer;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * The notes that the staff keep about a customer are not in it.
 *
 * @mixin Customer
 *
 * @property Customer $resource
 */
final class CustomerResource extends JsonResource
{
    /** One customer comes in `data`, which leaves room for more beside it. */
    public static $wrap = 'data';

    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'email' => $this->email,
            'phone' => $this->phone,
            'website' => $this->website,
            'plan' => $this->plan,
            'credit_limit' => $this->credit_limit,
            'customer_since' => $this->customer_since?->toDateString(),
            'address' => [
                'line1' => $this->address_line1,
                'line2' => $this->address_line2,
                'postal_code' => $this->address_postal_code,
                'city' => $this->address_city,
                'country' => $this->address_country,
            ],
            'tickets' => TicketResource::collection($this->whenLoaded('tickets')),
            'tickets_count' => $this->whenCounted('tickets'),
            'tickets_exists' => $this->whenHas('tickets_exists'),
            'latest_ticket' => new TicketResource($this->whenLoaded('latestTicket')),
            'invoices' => InvoiceResource::collection($this->whenLoaded('invoices')),
            'invoices_count' => $this->whenCounted('invoices'),
            'has_invoices' => $this->whenHas('invoices_exists'),
            'largest_invoice' => $this->whenNotNull(self::largestInvoice($this->resource)),
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
            'deleted_at' => $this->deleted_at,
        ];
    }

    private static function largestInvoice(Customer $customer): ?string
    {
        $total = $customer->getAttributes()['invoices_max_total'] ?? null;

        return is_numeric($total) ? PlainDecimal::format($total) : null;
    }
}
