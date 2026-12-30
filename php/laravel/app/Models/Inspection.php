<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

/**
 * What somebody found when they looked at a device.
 *
 * @property int $id
 * @property string $device_id
 * @property string $inspector
 * @property int $grade
 * @property list<array{area: string, severity: int, note?: string|null, position: array{int, int}, actions: list<string>}> $findings
 * @property CarbonImmutable $inspected_at
 */
#[Fillable(['inspector', 'grade', 'findings', 'inspected_at'])]
class Inspection extends Model
{
    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['findings' => 'array', 'inspected_at' => 'immutable_datetime'];
    }
}
