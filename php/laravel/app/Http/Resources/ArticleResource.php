<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Article;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Article
 */
final class ArticleResource extends JsonResource
{
    /**
     * The whole world can read this, so the author is an id and a name, and nothing else of the account.
     *
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'slug' => $this->slug,
            'title' => $this->title,
            'excerpt' => $this->excerpt,
            'body' => $this->body,
            'status' => $this->status,
            'helpful_votes' => $this->helpful_votes,
            'published_at' => $this->published_at,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
            'author_id' => $this->user_id,
            'author' => $this->whenLoaded('author', fn (User $author) => $author->only(['id', 'name'])),
            'category_id' => $this->category_id,
            'category' => new CategoryResource($this->whenLoaded('category')),
            'cover' => new AttachmentResource($this->whenLoaded('cover')),
            'tags' => TagResource::collection($this->whenLoaded('tags')),
        ];
    }
}
