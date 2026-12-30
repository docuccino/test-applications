<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\MemberData;
use App\Data\UserData;
use App\Http\Requests\StoreMemberRequest;
use App\Models\Team;
use App\Support\Taken;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Gate;

/**
 * Who is in a team, and what they do there.
 */
final class MemberController
{
    /**
     * @return list<UserData>
     */
    public function index(Team $team): array
    {
        return MemberData::allOf($team);
    }

    public function store(StoreMemberRequest $request, Team $team): JsonResponse
    {
        $id = $request->integer('user_id');
        Taken::orWrite('user_id', fn () => $team->members()->attach($id, $request->safe()->only('role')), $request->messages()['user_id.unique']);

        return response()->json(MemberData::of($team->members()->findOrFail($id)), 201);
    }

    public function destroy(Team $team, string $user): Response
    {
        Gate::authorize('update', $team);
        abort_unless(ctype_digit($user), 404);
        abort_if($team->members()->detach($user) === 0, 404, "User {$user} is not in this team.");

        return response()->noContent();
    }
}
