<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Maker;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Attributes\Collects;
use Illuminate\Http\Resources\Json\ResourceCollection;
use Illuminate\Support\Collection;

/**
 * A page of makers as Laravel writes one by itself, with `links` and `meta`. The meta also has the countries to choose from.
 */
#[Collects(MakerRowResource::class)]
final class MakerCollection extends ResourceCollection
{
    /**
     * @return array{meta: array{countries: Collection<array-key, mixed>}}
     */
    public function with(Request $request): array
    {
        return ['meta' => ['countries' => Maker::query()->distinct()->orderBy('country')->pluck('country')]];
    }
}
