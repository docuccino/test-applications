<?php

declare(strict_types=1);

namespace App\Models;

use App\Data\Contact;
use App\Enums\Channel;
use App\Enums\Priority;
use App\Enums\TicketStatus;
use Carbon\CarbonImmutable;
use Database\Factories\TicketFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Scope;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasOne;
use Illuminate\Database\Eloquent\Relations\MorphMany;
use Illuminate\Database\Eloquent\Relations\MorphToMany;
use Illuminate\Database\Eloquent\SoftDeletes;
use Illuminate\Support\Facades\DB;

/**
 * One question from a customer. A deleted ticket is nowhere to be found until somebody restores it.
 *
 * @property int $id
 * @property string $reference
 * @property string $customer_id
 * @property int|null $team_id
 * @property int|null $assignee_id
 * @property string $subject
 * @property string $body
 * @property TicketStatus $status
 * @property Priority $priority
 * @property Channel $channel
 * @property string|null $message_id of the mail that it came with
 * @property string|null $status_reason what somebody said when they changed the status
 * @property Contact|null $contact
 * @property CarbonImmutable|null $due_on
 * @property CarbonImmutable|null $resolved_at
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 * @property CarbonImmutable|null $deleted_at
 */
#[Fillable(['customer_id', 'message_id', 'team_id', 'subject', 'body', 'priority', 'channel', 'due_on', 'contact'])]
class Ticket extends Model
{
    /** @use HasFactory<TicketFactory> */
    use HasFactory, SoftDeletes;

    protected $attributes = ['status' => TicketStatus::Open->value];

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'status' => TicketStatus::class,
            'priority' => Priority::class,
            'channel' => Channel::class,
            'contact' => Contact::class,
            'due_on' => 'immutable_date',
            'resolved_at' => 'immutable_datetime',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
            'deleted_at' => 'immutable_datetime',
        ];
    }

    /**
     * An old ticket still shows who asked, also when that customer was deleted.
     *
     * @return BelongsTo<Customer, $this>
     */
    public function customer(): BelongsTo
    {
        return $this->belongsTo(Customer::class)->withTrashed();
    }

    /**
     * @return BelongsTo<Team, $this>
     */
    public function team(): BelongsTo
    {
        return $this->belongsTo(Team::class);
    }

    /**
     * @return BelongsTo<User, $this>
     */
    public function assignee(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }

    /**
     * @return HasMany<Comment, $this>
     */
    public function comments(): HasMany
    {
        return $this->hasMany(Comment::class);
    }

    /**
     * @return HasOne<Rating, $this>
     */
    public function rating(): HasOne
    {
        return $this->hasOne(Rating::class);
    }

    /**
     * @return MorphToMany<Tag, $this>
     */
    public function tags(): MorphToMany
    {
        return $this->morphToMany(Tag::class, 'taggable');
    }

    /**
     * @return MorphMany<Attachment, $this>
     */
    public function attachments(): MorphMany
    {
        return $this->morphMany(Attachment::class, 'attachable');
    }

    /**
     * What somebody still has to work on.
     *
     * @param  Builder<self>  $query
     */
    #[Scope]
    protected function unfinished(Builder $query): void
    {
        $query->whereIn('status', TicketStatus::unfinished());
    }

    /**
     * The tickets that should have been answered by now.
     *
     * @param  Builder<self>  $query
     */
    #[Scope]
    protected function overdue(Builder $query): void
    {
        $query->whereBeforeToday('due_on')->whereIn('status', TicketStatus::unfinished());
    }

    /**
     * Go to another status, or answer with a 409 when there is no way from here.
     */
    public function moveTo(TicketStatus $next, ?string $reason = null): void
    {
        abort_unless($this->status->canBecome($next), 409, $this->cannotBecome($next));

        DB::transaction(function () use ($next, $reason): void {
            // Another request can have moved it meanwhile.
            $now = self::query()->lockForUpdate()->findOrFail($this->id);
            abort_unless($now->status === $this->status, 409, $now->cannotBecome($next));
            if ($next === TicketStatus::Open) {
                Team::keepPlaceIn($now->team_id);
            }

            $this->forceFill([
                'status' => $next,
                'status_reason' => $reason,
                'resolved_at' => match ($next) {
                    TicketStatus::Resolved => now(),
                    TicketStatus::Open => null,
                    default => $this->resolved_at,
                },
            ])->save();
        });
    }

    public function cannotBecome(TicketStatus $next): string
    {
        return "A ticket can't go from {$this->status->value} to {$next->value}.";
    }
}
