<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

/**
 * An amount in cents that was taken off a credit.
 *
 * @property int $id
 * @property int $credit_id
 * @property int $amount
 * @property string $reference
 * @property CarbonImmutable $created_at
 */
#[Fillable(['amount', 'reference'])]
class CreditCharge extends Model
{
    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['amount' => 'integer', 'created_at' => 'immutable_datetime', 'updated_at' => 'immutable_datetime'];
    }
}
