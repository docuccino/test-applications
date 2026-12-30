<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Models\Article;
use App\Models\Attachment;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Attachment
 */
final class AttachmentResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'attachable_type' => $this->attachable_type,
            'attachable_id' => $this->attachable_id,
            'name' => $this->name,
            'content_type' => $this->content_type,
            'size' => $this->size,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
            'attachable' => $this->whenLoaded('attachable', fn () => match (true) {
                $this->attachable instanceof Article => new ArticleResource($this->attachable),
                default => null,
            }),
        ];
    }
}
