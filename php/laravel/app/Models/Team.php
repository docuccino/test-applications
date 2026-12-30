<?php

declare(strict_types=1);

namespace App\Models;

use App\Data\TeamSettings;
use App\Enums\TicketStatus;
use Carbon\CarbonImmutable;
use Database\Factories\TeamFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\Relations\HasManyThrough;
use Illuminate\Database\Eloquent\Relations\HasOne;
use Illuminate\Database\Eloquent\Relations\Pivot;

/**
 * A team answers one kind of ticket.
 *
 * @property int $id
 * @property string $name
 * @property string $slug
 * @property string|null $email
 * @property TeamSettings $settings
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Fillable(['name', 'slug', 'email', 'settings'])]
class Team extends Model
{
    /** @use HasFactory<TeamFactory> */
    use HasFactory;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'settings' => TeamSettings::class,
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }

    /**
     * @return BelongsToMany<User, $this, Pivot, 'membership'>
     */
    public function members(): BelongsToMany
    {
        return $this->belongsToMany(User::class)->as('membership')->withPivot('role')->withTimestamps()->orderBy('name');
    }

    /**
     * @return HasOne<ServiceLevel, $this>
     */
    public function serviceLevel(): HasOne
    {
        return $this->hasOne(ServiceLevel::class);
    }

    /**
     * @return HasManyThrough<Comment, Ticket, $this>
     */
    public function comments(): HasManyThrough
    {
        return $this->hasManyThrough(Comment::class, Ticket::class);
    }

    /**
     * @return HasMany<Ticket, $this>
     */
    public function tickets(): HasMany
    {
        return $this->hasMany(Ticket::class);
    }

    /**
     * Whether the team has as many open tickets as it can handle. A maximum of 0 is none at all.
     */
    public function isFull(): bool
    {
        $most = $this->settings->max_open;

        return $most > 0 && $this->tickets()->where('status', TicketStatus::Open)->count() >= $most;
    }

    /**
     * Refuse one more open ticket when the team is full. Call it in the transaction that writes the ticket: until that
     * ends, everybody else who wants the last place waits here.
     */
    public static function keepPlaceIn(?int $team): void
    {
        abort_if(self::query()->lockForUpdate()->find($team)?->isFull() ?? false, 429, "The team can't take any more tickets.");
    }
}
