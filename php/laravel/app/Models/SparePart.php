<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use DateTimeInterface;
use Illuminate\Database\Eloquent\Attributes\Appends;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Casts\Attribute;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Model;

/**
 * A part that we keep for repairs. Only colleagues see it, so the model itself is the answer.
 *
 * @property string $id
 * @property string $number
 * @property string $name
 * @property numeric-string $price
 * @property numeric-string $purchase_price
 * @property string|null $ordered_from
 * @property int $stock
 * @property CarbonImmutable|null $sold_until
 * @property string|null $drawing the path of the file
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 * @property-read bool $in_stock
 * @property-read string|null $drawing_url
 */
#[Fillable(['number', 'name', 'price', 'purchase_price', 'ordered_from', 'sold_until'])]
#[Hidden(['purchase_price', 'ordered_from', 'drawing'])]
#[Appends(['in_stock', 'drawing_url'])]
class SparePart extends Model
{
    use HasUuids;

    protected $attributes = ['ordered_from' => null, 'stock' => 0, 'sold_until' => null, 'drawing' => null];

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'price' => 'decimal:2',
            'purchase_price' => 'decimal:2',
            'stock' => 'integer',
            'sold_until' => 'immutable_date:Y-m',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    /**
     * Nobody asks at what time a part came.
     */
    protected function serializeDate(DateTimeInterface $date): string
    {
        return $date->format('Y-m-d');
    }

    /**
     * @return Attribute<bool, never>
     */
    protected function inStock(): Attribute
    {
        return Attribute::get(fn (): bool => $this->stock > 0);
    }

    /**
     * @return Attribute<string|null, never>
     */
    protected function drawingUrl(): Attribute
    {
        return Attribute::get(fn (): ?string => $this->drawing === null ? null : route('framework.parts.drawing', $this));
    }
}
