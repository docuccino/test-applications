<?php

declare(strict_types=1);

namespace App\Models;

use App\Casts\PlainDecimal;
use App\Casts\SpacedList;
use App\Enums\DeviceKind;
use Carbon\CarbonImmutable;
use Database\Factories\DeviceFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasOne;
use Illuminate\Database\Eloquent\Relations\MorphToMany;

/**
 * Something that the helpdesk looks after. A new one is not in service until somebody has set it up.
 *
 * @property string $id
 * @property int $maker_id
 * @property string|null $storeroom_id
 * @property string $serial_number
 * @property string $name
 * @property DeviceKind $kind
 * @property list<string> $colors
 * @property float $dimensions_width_cm
 * @property float $dimensions_height_cm
 * @property string $replacement_value
 * @property bool $in_service
 * @property string|null $photo_path
 * @property CarbonImmutable|null $purchased_on
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 * @property-read Maker $maker
 * @property-read CoursePlace $place only when it is read through a course
 */
#[Fillable([
    'maker_id', 'storeroom_id', 'serial_number', 'name', 'kind', 'colors', 'dimensions_width_cm', 'dimensions_height_cm',
    'replacement_value', 'purchased_on',
])]
class Device extends Model
{
    /** @use HasFactory<DeviceFactory> */
    use HasFactory, HasUuids;

    protected $attributes = ['colors' => '', 'in_service' => false];

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'kind' => DeviceKind::class,
            'colors' => SpacedList::class,
            'dimensions_width_cm' => 'float',
            'dimensions_height_cm' => 'float',
            'replacement_value' => PlainDecimal::class,
            'in_service' => 'boolean',
            'purchased_on' => 'immutable_date',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    /**
     * @return BelongsTo<Maker, $this>
     */
    public function maker(): BelongsTo
    {
        return $this->belongsTo(Maker::class);
    }

    /**
     * @return BelongsTo<Storeroom, $this>
     */
    public function storeroom(): BelongsTo
    {
        return $this->belongsTo(Storeroom::class);
    }

    /**
     * @return HasMany<Inspection, $this>
     */
    public function inspections(): HasMany
    {
        return $this->hasMany(Inspection::class);
    }

    /**
     * @return HasOne<Inspection, $this>
     */
    public function firstInspection(): HasOne
    {
        return $this->hasOne(Inspection::class)->oldestOfMany();
    }

    /**
     * @return HasOne<DeviceNetwork, $this>
     */
    public function network(): HasOne
    {
        return $this->hasOne(DeviceNetwork::class);
    }

    /**
     * @return HasMany<Loan, $this>
     */
    public function loans(): HasMany
    {
        return $this->hasMany(Loan::class);
    }

    /**
     * Who has it today. The device is back after the last day.
     *
     * @return HasOne<Loan, $this>
     */
    public function currentLoan(): HasOne
    {
        return $this->loans()->one()->ofMany(['due_on' => 'max', 'id' => 'max'], fn (Builder $loans) => $loans->where('starts_on', '<=', today())->where('due_on', '>=', today()));
    }

    /**
     * @return MorphToMany<Topic, $this>
     */
    public function topics(): MorphToMany
    {
        return $this->morphToMany(Topic::class, 'topicable');
    }
}
