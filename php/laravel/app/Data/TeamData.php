<?php

declare(strict_types=1);

namespace App\Data;

use Carbon\CarbonImmutable;
use Spatie\LaravelData\Data;

final class TeamData extends Data
{
    public function __construct(
        public int $id,
        public string $name,
        public string $slug,
        public ?string $email,
        public TeamSettings $settings,
        public CarbonImmutable $created_at,
        public CarbonImmutable $updated_at,
    ) {}
}
