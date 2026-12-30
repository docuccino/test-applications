<?php

declare(strict_types=1);

namespace App\Casts;

use Illuminate\Contracts\Database\Eloquent\CastsAttributes;
use Illuminate\Database\Eloquent\Model;

/**
 * Short words in one column, such as "#f4b400 #6b8e23".
 *
 * @implements CastsAttributes<list<string>, list<string>>
 */
final class SpacedList implements CastsAttributes
{
    public function get(Model $model, string $key, mixed $value, array $attributes): array
    {
        return is_string($value) && $value !== '' ? explode(' ', $value) : [];
    }

    public function set(Model $model, string $key, mixed $value, array $attributes): string
    {
        return is_array($value) ? implode(' ', $value) : '';
    }
}
