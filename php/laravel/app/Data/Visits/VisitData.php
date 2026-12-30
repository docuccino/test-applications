<?php

declare(strict_types=1);

namespace App\Data\Visits;

use App\Enums\VisitResult;
use App\Models\Visit;
use Carbon\CarbonImmutable;
use Spatie\LaravelData\Attributes\MapOutputName;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Lazy;
use Spatie\LaravelData\Mappers\SnakeCaseMapper;

/**
 * A visit as clients see it. Who is part of it comes with `include`.
 */
#[MapOutputName(SnakeCaseMapper::class)]
final class VisitData extends Data
{
    public function __construct(
        public readonly string $id,
        public readonly CarbonImmutable $startsAt,
        public readonly CarbonImmutable $endsAt,
        public readonly Place $place,
        public readonly ?string $note,
        public readonly ?VisitResult $result,
        public readonly ?VisitOutcome $outcome,
        public readonly Lazy|VisitedCustomer $customer,
        public readonly Lazy|VisitingTechnician $technician,
    ) {}

    /** It is worked out, so it is not in the database. */
    public int $minutes {
        get => (int) $this->startsAt->diffInMinutes($this->endsAt);
    }

    public static function fromModel(Visit $visit): self
    {
        return new self(
            id: $visit->id,
            startsAt: $visit->starts_at,
            endsAt: $visit->ends_at,
            place: Place::from($visit->place),
            note: $visit->note,
            result: $visit->result,
            outcome: $visit->outcome === null ? null : VisitOutcome::from($visit->outcome),
            customer: Lazy::create(fn () => VisitedCustomer::from($visit->customer)),
            technician: Lazy::create(fn () => VisitingTechnician::from($visit->technician)),
        );
    }

    /**
     * @return list<string>
     */
    public static function allowedRequestIncludes(): array
    {
        return ['customer', 'technician'];
    }

    public function defaultWrap(): string
    {
        return 'data';
    }
}
