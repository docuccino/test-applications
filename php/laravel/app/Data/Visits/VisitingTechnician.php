<?php

declare(strict_types=1);

namespace App\Data\Visits;

use Spatie\LaravelData\Data;

final class VisitingTechnician extends Data
{
    public function __construct(public readonly int $id, public readonly string $name) {}
}
