<?php

declare(strict_types=1);

namespace App\Rules;

use Closure;
use Illuminate\Contracts\Validation\DataAwareRule;
use Illuminate\Contracts\Validation\ValidationRule;

/**
 * The parts together cost no more than the limit that is beside them.
 */
final class WithinPriceLimit implements DataAwareRule, ValidationRule
{
    /** @var array<string, mixed> */
    private array $data = [];

    /**
     * @param  array<string, mixed>  $data
     */
    public function setData(array $data): static
    {
        $this->data = $data;

        return $this;
    }

    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        $limit = $this->data['price_limit'] ?? null;
        if (! is_int($limit) || ! is_array($value)) {
            return;
        }
        $total = 0;
        foreach ($value as $part) {
            // The rules of each part say what is wrong with it.
            $quantity = is_array($part) ? $part['quantity'] ?? 0 : 0;
            $price = is_array($part) ? $part['price'] ?? 0 : 0;
            $total += is_int($quantity) && is_int($price) ? $quantity * $price : 0;
        }
        if ($total > $limit) {
            $fail('The parts cost more than the price limit.');
        }
    }
}
