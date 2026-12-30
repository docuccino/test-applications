<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Database\Factories\CreditFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;

/**
 * Support that was paid in advance. A customer buys it first and spends it later.
 *
 * @property int $id
 * @property string $holder
 * @property int $balance in cents
 * @property CarbonImmutable $expires_on
 * @property string|null $partner
 * @property string|null $frozen_by the reference of the ticket that says why
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Fillable(['holder', 'balance', 'expires_on'])]
class Credit extends Model
{
    /** @use HasFactory<CreditFactory> */
    use HasFactory;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'balance' => 'integer',
            'expires_on' => 'immutable_date:Y-m-d',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    /**
     * @return HasMany<CreditCharge, $this>
     */
    public function charges(): HasMany
    {
        return $this->hasMany(CreditCharge::class);
    }

    /**
     * It can be used on its last day, and not after it.
     */
    public function refuseExpired(): void
    {
        abort_if($this->expires_on->isBefore(today()), 410, 'The credit has expired.');
    }
}
