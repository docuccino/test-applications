<?php

declare(strict_types=1);

namespace App\Models;

use App\Support\StoredFiles;
use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\MorphTo;

/**
 * A file that hangs on an article, a ticket or a comment. Where it is stored is nobody's business.
 *
 * @property string $id
 * @property string $attachable_type
 * @property int $attachable_id
 * @property string $name
 * @property string $path
 * @property string $content_type
 * @property int $size
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Fillable(['name', 'path', 'content_type', 'size'])]
class Attachment extends Model
{
    use HasUuids;

    protected static function booted(): void
    {
        static::deleted(fn (self $attachment) => StoredFiles::deleteAfter('local', $attachment->path));
    }

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['created_at' => 'immutable_datetime', 'updated_at' => 'immutable_datetime'];
    }

    /**
     * @return MorphTo<Model, $this>
     */
    public function attachable(): MorphTo
    {
        return $this->morphTo();
    }
}
