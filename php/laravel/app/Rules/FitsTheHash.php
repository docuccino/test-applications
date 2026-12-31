<?php

declare(strict_types=1);

namespace App\Rules;

use Closure;
use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Translation\PotentiallyTranslatedString;

/**
 * The hash of a password reads no more than 72 bytes, and would cut a longer one without a word. A letter such as é takes
 * more than one. A null byte is where some hashes stop reading, so that of Laravel refuses it with an error.
 */
final class FitsTheHash implements ValidationRule
{
    /**
     * @param  Closure(string, ?string=): PotentiallyTranslatedString  $fail
     */
    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        if (is_string($value) && strlen($value) > 72) {
            $fail('The :attribute field must not be longer than 72 bytes.')->translate();
        }
        if (is_string($value) && str_contains($value, "\0")) {
            $fail('The :attribute field must not contain a null byte.')->translate();
        }
    }
}
