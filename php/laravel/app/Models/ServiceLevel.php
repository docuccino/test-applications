<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Table;
use Illuminate\Database\Eloquent\Model;

/**
 * How fast a team promises to answer.
 *
 * @property int $id
 * @property int $team_id
 * @property int $first_response_minutes
 * @property int|null $resolution_minutes
 * @property bool $business_hours
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Table('sla_policies')]
#[Fillable(['first_response_minutes', 'resolution_minutes', 'business_hours'])]
class ServiceLevel extends Model
{
    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['business_hours' => 'boolean', 'created_at' => 'immutable_datetime', 'updated_at' => 'immutable_datetime'];
    }
}
