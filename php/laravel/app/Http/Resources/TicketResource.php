<?php

declare(strict_types=1);

namespace App\Http\Resources;

use App\Data\TeamData;
use App\Data\UserData;
use App\Models\Team;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

/**
 * Whoever loads the relations also asks whether the token may read them.
 *
 * @mixin Ticket
 */
final class TicketResource extends JsonResource
{
    /**
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        return [
            'id' => $this->id,
            'reference' => $this->reference,
            'subject' => $this->subject,
            'body' => $this->body,
            'status' => $this->status,
            'priority' => $this->priority,
            'channel' => $this->channel,
            'due_on' => $this->due_on?->toDateString(),
            'status_reason' => $this->status_reason,
            'contact' => $this->contact,
            'resolved_at' => $this->resolved_at,
            'created_at' => $this->created_at,
            'updated_at' => $this->updated_at,
            'deleted_at' => $this->deleted_at,
            'customer_id' => $this->customer_id,
            'customer' => new CustomerResource($this->whenLoaded('customer')),
            'team_id' => $this->team_id,
            'team' => $this->whenLoaded('team', fn (Team $team) => TeamData::from($team)),
            'assignee_id' => $this->assignee_id,
            'assignee' => $this->whenLoaded('assignee', fn (User $assignee) => UserData::from($assignee)),
            'tags' => TagResource::collection($this->whenLoaded('tags')),
            'rating' => new RatingResource($this->whenLoaded('rating')),
            'comments' => CommentResource::collection($this->whenLoaded('comments')),
            'comments_count' => $this->whenCounted('comments'),
            'attachments' => AttachmentResource::collection($this->whenLoaded('attachments')),
        ];
    }
}
