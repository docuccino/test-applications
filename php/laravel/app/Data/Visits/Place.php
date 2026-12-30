<?php

declare(strict_types=1);

namespace App\Data\Visits;

use App\Enums\PlaceType;
use Spatie\LaravelData\Attributes\PropertyForMorph;
use Spatie\LaravelData\Contracts\PropertyMorphableData;
use Spatie\LaravelData\Data;

/**
 * Where a visit is. The type says which of the two it is, and so which fields it has.
 */
abstract class Place extends Data implements PropertyMorphableData
{
    public function __construct(#[PropertyForMorph] public readonly PlaceType $type) {}

    /**
     * @param  array<string, mixed>  $properties
     * @return class-string<self>|null
     */
    public static function morph(array $properties): ?string
    {
        return match ($properties['type'] ?? null) {
            PlaceType::OnSite => OnSite::class,
            PlaceType::Remote => Remote::class,
            default => null,
        };
    }
}
