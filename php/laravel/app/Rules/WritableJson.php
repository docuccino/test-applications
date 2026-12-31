<?php

declare(strict_types=1);

namespace App\Rules;

use Closure;
use Illuminate\Contracts\Validation\ValidationRule;

/**
 * PHP can read some JSON that it cannot write again: a number such as 1e999, and lists in lists without end.
 */
final class WritableJson implements ValidationRule
{
    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        if (! is_string($value) || json_encode(json_decode($value), depth: 100) === false) {
            $fail('The :attribute field has a number that is too large, or too many levels.')->translate();
        }
    }
}
