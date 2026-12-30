<?php

declare(strict_types=1);

namespace App\Models;

use App\Enums\ArticleStatus;
use Carbon\CarbonImmutable;
use Database\Factories\ArticleFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\MorphMany;
use Illuminate\Database\Eloquent\Relations\MorphOne;
use Illuminate\Database\Eloquent\Relations\MorphToMany;

/**
 * An answer that customers can read before they ask.
 *
 * @property int $id
 * @property int $user_id
 * @property int $category_id
 * @property string $slug
 * @property string $title
 * @property string|null $excerpt
 * @property string $body
 * @property ArticleStatus $status
 * @property int $helpful_votes
 * @property int $unhelpful_votes
 * @property CarbonImmutable|null $published_at
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Fillable(['category_id', 'slug', 'title', 'excerpt', 'body'])]
class Article extends Model
{
    /** @use HasFactory<ArticleFactory> */
    use HasFactory;

    protected $attributes = [
        'status' => ArticleStatus::Draft->value,
        'helpful_votes' => 0,
        'unhelpful_votes' => 0,
    ];

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'status' => ArticleStatus::class,
            'published_at' => 'immutable_datetime',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    public function getRouteKeyName(): string
    {
        return 'slug';
    }

    /**
     * @return BelongsTo<User, $this>
     */
    public function author(): BelongsTo
    {
        return $this->belongsTo(User::class, 'user_id');
    }

    /**
     * @return BelongsTo<Category, $this>
     */
    public function category(): BelongsTo
    {
        return $this->belongsTo(Category::class);
    }

    /**
     * @return MorphToMany<Tag, $this>
     */
    public function tags(): MorphToMany
    {
        return $this->morphToMany(Tag::class, 'taggable');
    }

    /**
     * A new one replaces the one before, so there is one at most.
     *
     * @return MorphMany<Attachment, $this>
     */
    public function covers(): MorphMany
    {
        return $this->morphMany(Attachment::class, 'attachable');
    }

    /**
     * The picture at the top.
     *
     * @return MorphOne<Attachment, $this>
     */
    public function cover(): MorphOne
    {
        return $this->morphOne(Attachment::class, 'attachable')->latestOfMany();
    }

    /**
     * @param  Builder<self>  $query
     */
    #[Scope]
    protected function published(Builder $query): void
    {
        $query->where('status', ArticleStatus::Published);
    }

    public function isPublished(): bool
    {
        return $this->status === ArticleStatus::Published;
    }

    /**
     * How many of the readers it helped, from 0 to 1.
     */
    public function helpfulRate(): float
    {
        $votes = $this->helpful_votes + $this->unhelpful_votes;

        return $votes === 0 ? 0.0 : $this->helpful_votes / $votes;
    }

    public function publish(): void
    {
        $this->forceFill(['status' => ArticleStatus::Published, 'published_at' => now()])->save();
    }

    public function withdraw(): void
    {
        $this->forceFill(['status' => ArticleStatus::Draft, 'published_at' => null])->save();
    }
}
