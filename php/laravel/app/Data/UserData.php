<?php

declare(strict_types=1);

namespace App\Data;

use App\Enums\Role;
use App\Models\User;
use Carbon\CarbonImmutable;
use Spatie\LaravelData\Data;

/**
 * An account, for its owner and for the staff. The world only gets a name.
 */
class UserData extends Data
{
    final public function __construct(
        public int $id,
        public string $name,
        public string $email,
        public Role $role,
        public bool $admin,
        public string $timezone,
        public ?Preferences $preferences,
        public ?CarbonImmutable $email_verified_at,
        public ?CarbonImmutable $suspended_at,
        public CarbonImmutable $created_at,
        public CarbonImmutable $updated_at,
    ) {}

    public static function fromModel(User $user): static
    {
        return new static(
            id: $user->id,
            name: $user->name,
            email: $user->email,
            role: $user->role,
            admin: $user->is_admin,
            timezone: $user->timezone,
            preferences: $user->preferences,
            email_verified_at: $user->email_verified_at,
            suspended_at: $user->suspended_at,
            created_at: $user->created_at,
            updated_at: $user->updated_at,
        );
    }
}
