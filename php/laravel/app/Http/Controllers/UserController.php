<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\TeamData;
use App\Data\UserData;
use App\Http\Requests\ChangeRoleRequest;
use App\Models\Team;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\Pagination\LengthAwarePaginator;
use Illuminate\Http\Response;
use Illuminate\Validation\ValidationException;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\QueryBuilder;

/**
 * The accounts, for administrators.
 */
final class UserController
{
    /**
     * @return LengthAwarePaginator<int, UserData>
     */
    public function index(): LengthAwarePaginator
    {
        return QueryBuilder::for(User::class)
            ->allowedFields()
            ->allowedFilters(
                AllowedFilter::groupOr('search', [AllowedFilter::partial('name'), AllowedFilter::partial('email')]),
                AllowedFilter::exact('role'),
                AllowedFilter::exact('admin', 'is_admin'),
            )
            ->allowedSorts('name', 'email')
            ->allowedIncludes('teams')
            ->defaultSort('id')
            ->paginate(50)
            ->withQueryString()
            ->through(fn (User $user) => UserData::from($user)->additional(array_filter([
                'teams' => $user->relationLoaded('teams') ? $user->teams->map(fn (Team $team) => TeamData::from($team)) : null,
                'teams_count' => $user->getAttributes()['teams_count'] ?? null,
                'teams_exists' => $user->getAttributes()['teams_exists'] ?? null,
            ], fn (mixed $value) => $value !== null)));
    }

    /**
     * Change what somebody may do. Whoever is not said to be an administrator is none from now on.
     */
    public function changeRole(#[CurrentUser] User $administrator, ChangeRoleRequest $request, User $user): UserData
    {
        $columns = $request->columns();
        throw_if($user->is($administrator) && ($columns['is_admin'] ?? true) === false, ValidationException::withMessages([
            'admin' => "You can't take this from yourself. Ask another administrator.",
        ]));
        // Two administrators could do this to each other at once, and then there would be none.
        $administrator->writeIfUnchanged(fn () => $user->forceFill($columns)->save());

        return UserData::from($user);
    }

    /**
     * Lock somebody out. RequireActive refuses their tokens from now on.
     */
    public function suspend(#[CurrentUser] User $administrator, User $user): Response
    {
        abort_if($user->is($administrator), 422, "You can't suspend yourself.");
        $administrator->writeIfUnchanged(fn () => $user->forceFill(['suspended_at' => now()])->save());

        return response()->noContent();
    }
}
