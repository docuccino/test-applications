<?php

declare(strict_types=1);

namespace App\Data\Visits;

use App\Enums\PlaceType;
use Spatie\LaravelData\Attributes\Validation\Max;
use Spatie\LaravelData\Attributes\Validation\Url;

final class Remote extends Place
{
    public function __construct(#[Max(255), Url('https')] public readonly string $link)
    {
        parent::__construct(PlaceType::Remote);
    }
}
