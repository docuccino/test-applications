<?php

declare(strict_types=1);

namespace App\Models;

use App\Casts\PlainDecimal;
use App\Enums\Plan;
use App\Exceptions\PlanDoesNotInclude;
use Carbon\CarbonImmutable;
use Database\Factories\CustomerFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasOne;
use Illuminate\Database\Eloquent\SoftDeletes;

/**
 * A person or a company that asks for help.
 *
 * @property string $id
 * @property string $name
 * @property string $email
 * @property string|null $phone
 * @property string|null $website
 * @property Plan $plan
 * @property string $credit_limit
 * @property CarbonImmutable|null $customer_since
 * @property string $address_line1
 * @property string|null $address_line2
 * @property string $address_postal_code
 * @property string $address_city
 * @property string $address_country
 * @property string|null $internal_notes
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 * @property CarbonImmutable|null $deleted_at
 */
#[Fillable(['name', 'email', 'phone', 'website', 'address_line1', 'address_line2', 'address_postal_code', 'address_city', 'address_country', 'plan', 'credit_limit', 'customer_since', 'internal_notes'])]
#[Hidden(['internal_notes'])]
class Customer extends Model
{
    /** @use HasFactory<CustomerFactory> */
    use HasFactory, HasUuids, SoftDeletes;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'plan' => Plan::class,
            'credit_limit' => PlainDecimal::class,
            'customer_since' => 'immutable_date',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
            'deleted_at' => 'immutable_datetime',
        ];
    }

    /**
     * @return HasMany<Ticket, $this>
     */
    public function tickets(): HasMany
    {
        return $this->hasMany(Ticket::class);
    }

    /**
     * @return HasOne<Ticket, $this>
     */
    public function latestTicket(): HasOne
    {
        return $this->hasOne(Ticket::class)->latestOfMany();
    }

    /**
     * @return HasMany<Invoice, $this>
     */
    public function invoices(): HasMany
    {
        return $this->hasMany(Invoice::class);
    }

    /**
     * Answer with a 402 when the customer pays for less than this.
     */
    public function requirePlan(Plan $least): void
    {
        $this->plan->includes($least) || throw new PlanDoesNotInclude($this->plan, $least);
    }
}
