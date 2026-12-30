<?php

declare(strict_types=1);

namespace App\Models;

use Carbon\CarbonImmutable;
use Database\Factories\MakerFactory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;

/**
 * @property int $id
 * @property string $name
 * @property string $sort_name
 * @property string $country
 * @property string|null $website
 * @property CarbonImmutable $founded_on
 * @property CarbonImmutable|null $closed_on
 */
class Maker extends Model
{
    /** @use HasFactory<MakerFactory> */
    use HasFactory;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['founded_on' => 'immutable_date', 'closed_on' => 'immutable_date'];
    }
}
