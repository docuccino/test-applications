<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Data\UserData;
use App\Models\Comment;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * @mixin Comment
 */
final class CommentResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'ticket_id' => $this->ticket_id,
            'body' => $this->body,
            'internal' => $this->internal,
            'author_id' => $this->user_id,
            'author' => $this->whenLoaded('author', fn (User $author) => UserData::from($author)),
            'attachments' => AttachmentResource::collection($this->whenLoaded('attachments')),
            'ticket' => new TicketResource($this->whenLoaded('ticket')),
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
        ];
    }
}
