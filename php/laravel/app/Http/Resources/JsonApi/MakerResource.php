<?php

declare(strict_types=1);

namespace App\Http\Resources\JsonApi;

use App\Models\Maker;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\JsonApi\JsonApiResource;

/**
 * @mixin Maker
 */
final class MakerResource extends JsonApiResource
{
    /**
     * @return array<string, mixed>
     */
    public function toAttributes(Request $request): array
    {
        return [
            'name' => $this->name,
            'country' => $this->country,
            'founded_on' => $this->founded_on->toDateString(),
        ];
    }
}
