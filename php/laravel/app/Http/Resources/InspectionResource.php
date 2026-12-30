<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Inspection;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Inspection
 */
final class InspectionResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'device_id' => $this->device_id,
            'inspector' => $this->inspector,
            'grade' => $this->grade,
            'findings' => $this->findings,
            'inspected_at' => $this->inspected_at,
        ];
    }
}
