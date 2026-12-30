<?php

declare(strict_types=1);

namespace App\Models;

use App\Casts\PlainDecimal;
use Brick\Math\BigDecimal;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

/**
 * @property int $id
 * @property string $invoice_id
 * @property string $description
 * @property int $quantity
 * @property string $unit_price
 */
#[Fillable(['description', 'quantity', 'unit_price'])]
class InvoiceLine extends Model
{
    public $timestamps = false;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['quantity' => 'integer', 'unit_price' => PlainDecimal::class];
    }

    /**
     * What the line adds to its invoice.
     */
    public function amount(): BigDecimal
    {
        return BigDecimal::of($this->unit_price)->multipliedBy($this->quantity);
    }
}
