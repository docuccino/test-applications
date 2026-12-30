<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Article;
use App\Models\Category;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * An article in a list, without its body.
 *
 * @mixin Article
 */
final class ArticleSummaryResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'slug' => $this->slug,
            'title' => $this->title,
            'excerpt' => $this->excerpt,
            'helpful_rate' => $this->helpfulRate(),
            'category' => $this->whenLoaded('category', fn (Category $category) => $category->only(['id', 'name'])),
        ];
    }
}
