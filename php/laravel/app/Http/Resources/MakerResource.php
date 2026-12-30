<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Maker;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Maker
 */
final class MakerResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'name' => $this->name,
            'country' => $this->country,
            'founded_on' => $this->founded_on->toDateString(),
            'closed_on' => $this->closed_on?->toDateString(),
            'website' => $this->website,
        ];
    }
}
