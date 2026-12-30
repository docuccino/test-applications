<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\ServiceLevel;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin ServiceLevel
 */
final class ServiceLevelResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'team_id' => $this->team_id,
            'first_response' => self::time($this->first_response_minutes),
            'resolution' => $this->resolution_minutes === null ? null : self::time($this->resolution_minutes),
            'business_hours' => $this->business_hours,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
        ];
    }

    /**
     * The number, beside text that a person can read.
     *
     * @return array{minutes: int, label: string}
     */
    private static function time(int $minutes): array
    {
        return ['minutes' => $minutes, 'label' => sprintf('%dh %02dm', intdiv($minutes, 60), $minutes % 60)];
    }
}
