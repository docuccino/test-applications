<?php

declare(strict_types=1);

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphToMany;

/**
 * What a device or a course is about.
 *
 * @property int $id
 * @property string $name
 */
#[Fillable(['name'])]
class Topic extends Model
{
    /**
     * @return MorphToMany<Device, $this>
     */
    public function devices(): MorphToMany
    {
        return $this->morphedByMany(Device::class, 'topicable');
    }

    /**
     * @return MorphToMany<Course, $this>
     */
    public function courses(): MorphToMany
    {
        return $this->morphedByMany(Course::class, 'topicable')->announced();
    }
}
