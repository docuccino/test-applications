<?php

declare(strict_types=1);

namespace App\Data\Visits;

use App\Enums\VisitResult;
use Spatie\LaravelData\Attributes\MapName;
use Spatie\LaravelData\Attributes\Validation\Between;
use Spatie\LaravelData\Attributes\Validation\Max;
use Spatie\LaravelData\Attributes\Validation\Prohibited;
use Spatie\LaravelData\Attributes\Validation\Required;
use Spatie\LaravelData\Attributes\Validation\RulesWhenScenario;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Mappers\SnakeCaseMapper;
use Spatie\LaravelData\Optional;

/**
 * How a visit went. One that is done has a summary, and one that was missed has a reason, so the rules depend on the route.
 */
#[MapName(SnakeCaseMapper::class)]
final class VisitOutcome extends Data
{
    public function __construct(
        #[Between(0, 600)]
        public readonly int $travelMinutes,
        #[Max(1000), RulesWhenScenario(VisitResult::Done, new Required), RulesWhenScenario(VisitResult::Missed, new Prohibited)]
        public readonly Optional|string $summary,
        #[Max(200), RulesWhenScenario(VisitResult::Missed, new Required), RulesWhenScenario(VisitResult::Done, new Prohibited)]
        public readonly Optional|string $reason,
    ) {}
}
