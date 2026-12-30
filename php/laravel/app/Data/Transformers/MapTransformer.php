<?php

declare(strict_types=1);

namespace App\Data\Transformers;

use Spatie\LaravelData\Support\DataProperty;
use Spatie\LaravelData\Support\Transformation\TransformationContext;
use Spatie\LaravelData\Transformers\Transformer;

/**
 * An empty array of PHP is `[]` in JSON. A map without entries has to be `{}`.
 */
final class MapTransformer implements Transformer
{
    public function transform(DataProperty $property, mixed $value, TransformationContext $context): object
    {
        return (object) $value;
    }
}
