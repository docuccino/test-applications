<?php

declare(strict_types=1);

namespace App\Support;

use DateTimeInterface;
use Illuminate\Validation\Validator;

/**
 * The validator of Laravel fails with a 500 at a date that was sent as a very large number, because it gives Carbon the
 * number itself. This one gives it the same as text, which is no date.
 */
final class NumberSafeValidator extends Validator
{
    protected function getDateTime($value): ?DateTimeInterface
    {
        return parent::getDateTime(is_int($value) || is_float($value) ? (string) $value : $value);
    }
}
