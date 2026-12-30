<?php

declare(strict_types=1);

namespace App\Data\Inspections;

use Spatie\LaravelData\Data;
use Spatie\LaravelData\Support\Validation\ValidationContext;

/**
 * Between which temperatures the device stood.
 */
final class Climate extends Data
{
    public function __construct(public float $low, public float $high) {}

    /**
     * @return array<string, list<string>>
     */
    public static function rules(ValidationContext $context): array
    {
        return [
            'low' => ['required', 'numeric'],
            'high' => ['required', 'numeric', "gt:{$context->path->property('low')->get()}"],
        ];
    }
}
