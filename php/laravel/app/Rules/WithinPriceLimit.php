<?php

declare(strict_types=1);

namespace App\Rules;

use App\Models\SparePart;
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
        // The rules of each part say what is wrong with it.
        $parts = array_filter($value, fn (mixed $part) => is_array($part) && is_string($part['number'] ?? null) && is_int($part['quantity'] ?? null));
        $found = SparePart::query()->whereIn('number', array_column($parts, 'number'))->get()->keyBy('number');
        $total = array_sum(array_map(fn (array $part) => $part['quantity'] * ($found->get($part['number'])?->cents() ?? 0), $parts));
        if ($total > $limit) {
            $fail('The parts cost more than the price limit.');
        }
    }
}
