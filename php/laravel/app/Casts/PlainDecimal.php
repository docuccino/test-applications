<?php

declare(strict_types=1);

namespace App\Casts;

use Brick\Math\BigDecimal;
use Brick\Math\RoundingMode;
use Illuminate\Contracts\Database\Eloquent\CastsAttributes;
use Illuminate\Database\Eloquent\Model;

/**
 * An amount as text, such as "500" or "1250.5". A number of JSON is a float for many clients, and a float loses cents.
 *
 * @implements CastsAttributes<string, string>
 */
final class PlainDecimal implements CastsAttributes
{
    public static function format(BigDecimal|int|float|string $amount): string
    {
        // SQLite gives a decimal back as a float, which has its cents until the 15th digit.
        $amount = $amount instanceof BigDecimal ? $amount : BigDecimal::of((string) $amount);

        return (string) $amount->toScale(2, RoundingMode::HalfUp)->strippedOfTrailingZeros();
    }

    public function get(Model $model, string $key, mixed $value, array $attributes): ?string
    {
        return is_numeric($value) ? self::format($value) : null;
    }

    public function set(Model $model, string $key, mixed $value, array $attributes): mixed
    {
        return $value;
    }
}
