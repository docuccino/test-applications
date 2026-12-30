<?php

declare(strict_types=1);

namespace App\Data\Inspections;

use Spatie\LaravelData\Data;
use Spatie\LaravelData\Support\Validation\ValidationContext;

/**
 * Who can mend it, and how long that may take.
 */
final class Repair extends Data
{
    public function __construct(public string $repairer, public int $hours, public int $max_hours) {}

    /**
     * @return array<string, list<string>>
     */
    public static function rules(ValidationContext $context): array
    {
        return [
            'repairer' => ['required', 'string', 'max:80'],
            'hours' => ['required', 'integer', "lt:{$context->path->property('max_hours')->get()}"],
            'max_hours' => ['required', 'integer'],
        ];
    }
}
