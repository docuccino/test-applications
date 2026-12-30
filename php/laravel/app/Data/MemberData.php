<?php

declare(strict_types=1);

namespace App\Data;

use App\Enums\MemberRole;
use App\Models\Team;
use App\Models\User;
use Carbon\CarbonImmutable;
use Spatie\LaravelData\Data;

/**
 * A user, with their place in a team.
 */
final class MemberData extends Data
{
    public function __construct(public MemberRole $role, public CarbonImmutable $created_at, public CarbonImmutable $updated_at) {}

    /**
     * @return list<UserData>
     */
    public static function allOf(Team $team): array
    {
        return array_values($team->members->map(self::of(...))->all());
    }

    /**
     * @param  User  $user  one of `Team::members()`
     */
    public static function of(User $user): UserData
    {
        return UserData::from($user)->additional(['membership' => self::from($user->getRelation('membership'))]);
    }
}
