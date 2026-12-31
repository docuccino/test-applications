<?php

declare(strict_types=1);

namespace App\Models;

use App\Enums\VisitResult;
use App\Policies\VisitPolicy;
use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\UsePolicy;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

/**
 * A technician goes to see a customer, or helps from afar.
 *
 * @property string $id
 * @property string $customer_id
 * @property int $technician_id
 * @property array<string, mixed> $place see App\Data\Visits\Place
 * @property string|null $note
 * @property CarbonImmutable $starts_at
 * @property CarbonImmutable $ends_at
 * @property VisitResult|null $result
 * @property array<string, mixed>|null $outcome see App\Data\Visits\VisitOutcome
 * @property CarbonImmutable $updated_at
 * @property-read Customer $customer
 * @property-read User $technician
 */
#[UsePolicy(VisitPolicy::class)]
#[Fillable(['customer_id', 'technician_id', 'place', 'note', 'starts_at', 'ends_at'])]
class Visit extends Model
{
    use HasUuids;

    /**
     * A visit to a customer who was deleted is hidden with them.
     */
    protected static function booted(): void
    {
        static::addGlobalScope('customer', fn (Builder $visits) => $visits->whereHas('customer'));
    }

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'place' => 'array',
            'result' => VisitResult::class,
            'outcome' => 'array',
            'starts_at' => 'immutable_datetime',
            'ends_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    /**
     * @return BelongsTo<Customer, $this>
     */
    public function customer(): BelongsTo
    {
        return $this->belongsTo(Customer::class);
    }

    /**
     * @return BelongsTo<User, $this>
     */
    public function technician(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }
}
