<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Maker;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * Only the columns that a client asked for.
 *
 * @mixin Maker
 */
final class MakerRowResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->whenHas('id'),
            'name' => $this->whenHas('name'),
            'country' => $this->whenHas('country'),
            'founded_on' => $this->whenHas('founded_on', fn () => $this->founded_on->toDateString()),
            'website' => $this->whenHas('website'),
        ];
    }
}
