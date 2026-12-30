<?php

declare(strict_types=1);

namespace App\Data\Visits;

use Carbon\CarbonImmutable;
use Spatie\LaravelData\Attributes\FromAuthenticatedUserProperty;
use Spatie\LaravelData\Attributes\FromRouteParameterProperty;
use Spatie\LaravelData\Attributes\MapName;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Mappers\SnakeCaseMapper;

/**
 * What a technician sends to plan a visit. Whose it is, and to whom, comes from the token and the path, whatever the body says.
 */
#[MapName(SnakeCaseMapper::class)]
final class VisitPlan extends Data
{
    public function __construct(
        #[FromRouteParameterProperty('customer', 'id')]
        public readonly string $customerId,
        #[FromAuthenticatedUserProperty('sanctum', 'id')]
        public readonly int $technicianId,
        public readonly Place $place,
        public readonly CarbonImmutable $startsAt,
        public readonly CarbonImmutable $endsAt,
        public readonly ?string $note = null,
    ) {}

    /**
     * @return array<string, list<string>>
     */
    public static function rules(): array
    {
        $time = 'date_format:'.config()->string('data.date_format');

        return [
            'starts_at' => ['bail', 'required', 'string', $time, 'after:now', 'before:+1 year'],
            'ends_at' => ['bail', 'required', 'string', $time, 'after:starts_at', 'before:+1 year'],
            'note' => ['nullable', 'string', 'max:500'],
        ];
    }
}
