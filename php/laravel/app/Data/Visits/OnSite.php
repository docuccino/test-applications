<?php

declare(strict_types=1);

namespace App\Data\Visits;

use App\Enums\PlaceType;
use Spatie\LaravelData\Attributes\MapName;
use Spatie\LaravelData\Attributes\Validation\Max;
use Spatie\LaravelData\Mappers\SnakeCaseMapper;

#[MapName(SnakeCaseMapper::class)]
final class OnSite extends Place
{
    public function __construct(#[Max(80)] public readonly string $room, public readonly bool $needsBadge = false)
    {
        parent::__construct(PlaceType::OnSite);
    }
}
