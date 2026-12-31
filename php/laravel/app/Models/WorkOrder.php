<?php

declare(strict_types=1);

namespace App\Models;

use App\Enums\Courier;
use App\Enums\WorkOrderState;
use App\Enums\WorkPlace;
use App\Http\Resources\WorkOrderResource;
use App\Policies\WorkOrderPolicy;
use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\UsePolicy;
use Illuminate\Database\Eloquent\Attributes\UseResource;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Support\Str;

/**
 * A device is mended, here or by its maker.
 *
 * @property string $id
 * @property string $code for whoever waits for the device: nobody can guess it
 * @property string $device_id
 * @property int|null $technician_id
 * @property WorkOrderState $state
 * @property WorkPlace $way
 * @property Courier|null $courier
 * @property CarbonImmutable|null $collect_on
 * @property string|null $warranty_number
 * @property int|null $price_limit in cents
 * @property array{email?: string, phone?: string} $contact
 * @property list<string> $accessories
 * @property list<array{number: string, name: string, quantity: int, price: int}> $parts what was taken from the stock, at its price in cents
 * @property array<string, mixed>|null $self_test
 * @property CarbonImmutable|null $finished_at
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 * @property-read Device $device
 * @property-read User|null $technician
 */
#[Fillable(['technician_id', 'way', 'courier', 'collect_on', 'warranty_number', 'price_limit', 'contact', 'accessories'])]
#[UsePolicy(WorkOrderPolicy::class)]
#[UseResource(WorkOrderResource::class)]
class WorkOrder extends Model
{
    use HasUuids;

    protected $attributes = ['state' => 'waiting', 'accessories' => '[]', 'parts' => '[]'];

    protected static function booted(): void
    {
        static::creating(function (WorkOrder $order): void {
            $order->code = Str::upper(Str::random(12));
        });
    }

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'state' => WorkOrderState::class,
            'way' => WorkPlace::class,
            'courier' => Courier::class,
            'collect_on' => 'immutable_date',
            'price_limit' => 'integer',
            'contact' => 'array',
            'accessories' => 'array',
            'parts' => 'array',
            'self_test' => 'array',
            'finished_at' => 'immutable_datetime',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    public function isOver(): bool
    {
        return in_array($this->state, [WorkOrderState::Finished, WorkOrderState::Abandoned], true);
    }

    /**
     * @return BelongsTo<Device, $this>
     */
    public function device(): BelongsTo
    {
        return $this->belongsTo(Device::class);
    }

    /**
     * @return BelongsTo<User, $this>
     */
    public function technician(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }
}
