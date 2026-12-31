<?php

declare(strict_types=1);

namespace App\Models;

use App\Data\Preferences;
use App\Enums\Role;
use App\Enums\Scope;
use Carbon\CarbonImmutable;
use Closure;
use Database\Factories\UserFactory;
use Illuminate\Contracts\Auth\MustVerifyEmail;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Support\Facades\DB;
use Laravel\Sanctum\HasApiTokens;

/**
 * Somebody who can sign in: the staff of the helpdesk, and its customers.
 *
 * What a person may do is never fillable, so no form can change it.
 *
 * @property int $id
 * @property string $name
 * @property string $email
 * @property Role $role
 * @property bool $is_admin
 * @property string $timezone
 * @property Preferences|null $preferences
 * @property string|null $avatar_path
 * @property array{secret: string, last_step: int, recovery_codes: list<string>}|null $two_factor see App\Auth\SecondFactor
 * @property CarbonImmutable|null $email_verified_at
 * @property CarbonImmutable|null $suspended_at
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Fillable(['name', 'email', 'password', 'timezone', 'preferences'])]
#[Hidden(['password', 'remember_token', 'two_factor', 'slack_id', 'provider', 'provider_id', 'is_screen'])]
class User extends Authenticatable implements MustVerifyEmail
{
    /** @use HasFactory<UserFactory> */
    use HasApiTokens, HasFactory, Notifiable;

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'role' => Role::class,
            'is_admin' => 'boolean',
            'is_screen' => 'boolean',
            'preferences' => Preferences::class,
            'email_verified_at' => 'immutable_datetime',
            'suspended_at' => 'immutable_datetime',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
            'password' => 'hashed',
            'two_factor' => 'encrypted:array',
        ];
    }

    /**
     * @return BelongsToMany<Team, $this>
     */
    public function teams(): BelongsToMany
    {
        return $this->belongsToMany(Team::class)->withPivot('role')->withTimestamps();
    }

    /**
     * @return HasMany<Article, $this>
     */
    public function articles(): HasMany
    {
        return $this->hasMany(Article::class);
    }

    /**
     * @return HasMany<Webhook, $this>
     */
    public function webhooks(): HasMany
    {
        return $this->hasMany(Webhook::class);
    }

    /**
     * @return HasMany<Ticket, $this>
     */
    public function assignedTickets(): HasMany
    {
        return $this->hasMany(Ticket::class, 'assignee_id');
    }

    /**
     * Write for somebody whose password was checked, unless the password, the address or the second factor changed since. Otherwise a
     * request that began before the owner changed a stolen password could bring the old one back, or make a token
     * that outlives it.
     *
     * @template T
     *
     * @param  Closure(): T  $write
     * @return T
     */
    public function writeIfUnchanged(Closure $write): mixed
    {
        return DB::transaction(function () use ($write) {
            $same = self::query()->whereKey($this->id)
                ->where('password', $this->getRawOriginal('password'))
                ->where('email', $this->getRawOriginal('email'))
                ->where('two_factor', $this->getRawOriginal('two_factor'))
                ->where('is_admin', $this->getRawOriginal('is_admin'))
                ->whereNull('suspended_at', not: $this->suspended_at !== null)
                ->lockForUpdate()
                ->exists();
            abort_unless($same, 409, 'Your account changed a moment ago. Try again.');

            return $write();
        });
    }

    public function isStaff(): bool
    {
        return $this->role !== Role::Customer;
    }

    /**
     * Whether the token of this request may read a kind of thing, such as `customers`.
     * An answer must not have in it what the route of that thing refuses.
     */
    public function mayRead(string $kind): bool
    {
        return array_any(Scope::toRead($kind), fn (Scope $scope) => $this->tokenCan($scope->value));
    }
}
