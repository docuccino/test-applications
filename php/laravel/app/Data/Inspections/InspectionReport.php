<?php

declare(strict_types=1);

namespace App\Data\Inspections;

use Carbon\CarbonImmutable;
use Spatie\LaravelData\Attributes\DataCollectionOf;
use Spatie\LaravelData\Attributes\WithCast;
use Spatie\LaravelData\Casts\DateTimeInterfaceCast;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Support\Validation\ValidationContext;

/**
 * What a technician sends after looking at a device.
 */
final class InspectionReport extends Data
{
    /** RFC 3339, with the hours from UTC or with a Z. */
    private const array EXACT = ['Y-m-d\TH:i:sP', 'Y-m-d\TH:i:sp'];

    /** What the panel of an older scanner sends, in UTC. */
    private const array FORMATS = [...self::EXACT, 'Y-m-d H:i'];

    /**
     * @param  list<Finding>  $findings
     */
    public function __construct(
        public string $inspector,
        #[WithCast(DateTimeInterfaceCast::class, format: self::FORMATS, setTimeZone: 'UTC')]
        public CarbonImmutable $inspected_at,
        public int $grade,
        #[DataCollectionOf(Finding::class)]
        public array $findings = [],
        public ?string $next_on = null,
        public ?string $signed_at = null,
        public ?Climate $climate = null,
    ) {}

    /**
     * @return array<string, list<mixed>>
     */
    public static function rules(ValidationContext $context): array
    {
        $grade = data_get($context->payload, 'grade');
        $isBad = is_numeric($grade) && $grade >= 4;

        return [
            'inspector' => ['bail', 'required', 'string', 'doesnt_start_with:temp-', 'max:80'],
            'inspected_at' => ['required', 'string', 'date_format:'.implode(',', self::FORMATS)],
            'next_on' => ['nullable', 'date', 'after:today'],
            'signed_at' => ['nullable', 'date_format:'.implode(',', self::EXACT)],
            'grade' => ['required', 'integer', 'between:1,5'],
            'findings' => [$isBad ? 'required' : 'nullable', 'list', 'max:10'],
            'climate' => ['nullable', 'array:low,high'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public static function messages(): array
    {
        return ['findings.required' => __('A grade of 4 or 5 needs at least one finding.')];
    }
}
