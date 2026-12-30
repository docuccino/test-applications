<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

/**
 * One attempt to pay an invoice. An attempt that took no money is deleted. See PayInvoice.
 *
 * @property int $id
 * @property string $invoice_id
 * @property string $idempotency_key what the client calls this payment, so that it is known when it is sent again
 * @property CarbonImmutable $charging_until when the request that charges the card has surely ended
 * @property array<string, mixed>|null $receipt empty until the card is charged
 */
#[Fillable(['invoice_id', 'idempotency_key', 'charging_until', 'receipt'])]
class Payment extends Model
{
    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['charging_until' => 'immutable_datetime', 'receipt' => 'array'];
    }
}
