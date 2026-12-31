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
            'sold_until' => 'immutable_date',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    public function cents(): int
    {
        return (int) str_replace('.', '', $this->price);
    }

    /**
     * Take parts from the stock, all of them or none. Call it in a transaction.
     *
     * @param  list<array{number: string, quantity: int}>  $wanted
     * @return list<array{number: string, name: string, quantity: int, price: int}>
     */
    public static function take(array $wanted): array
    {
        // Always in the same order, so that two repairs never wait for each other.
        usort($wanted, fn (array $a, array $b) => $a['number'] <=> $b['number']);

        return array_map(function (array $one): array {
            $part = self::query()->where('number', $one['number'])->firstOrFail();
            // The database looks and takes in one step, so two repairs cannot both get the last one.
            $taken = self::query()->whereKey($part->id)->where('stock', '>=', $one['quantity'])->decrement('stock', $one['quantity']);
            abort_if($taken === 0, 409, "There are not enough of {$part->number}.");

            return ['number' => $part->number, 'name' => $part->name, 'quantity' => $one['quantity'], 'price' => $part->cents()];
        }, $wanted);
    }

    /**
     * @param  list<array{number: string, name: string, quantity: int, price: int}>  $parts
     */
    public static function putBack(array $parts): void
    {
        foreach ($parts as $part) {
            self::query()->where('number', $part['number'])->increment('stock', $part['quantity']);
        }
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
