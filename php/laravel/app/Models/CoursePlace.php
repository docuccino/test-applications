<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Relations\Pivot;

/**
 * When a course uses a device, and how.
 *
 * @property int $position
 * @property string|null $instructions
 * @property CarbonImmutable $updated_at
 */
class CoursePlace extends Pivot
{
    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['updated_at' => 'immutable_datetime'];
    }
}
