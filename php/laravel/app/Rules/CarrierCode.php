<?php

declare(strict_types=1);

namespace App\Rules;

use Closure;
use Illuminate\Contracts\Validation\ValidationRule;

/**
 * The code of a courier begins with that of the carrier.
 */
final readonly class CarrierCode implements ValidationRule
{
    public function __construct(private string $carrier) {}

    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        if (! is_string($value) || ! str_starts_with($value, $this->carrier)) {
            $fail("The :attribute must start with a carrier's code, such as :carrier.")->translate(['carrier' => $this->carrier]);
        }
    }
}
