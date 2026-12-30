<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\MemberData;
use App\Data\TeamData;
use App\Http\Requests\SaveTeamRequest;
use App\Http\Resources\CommentResource;
use App\Http\Resources\ServiceLevelResource;
use App\Models\Team;
use App\Models\User;
use App\Support\Taken;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

final class TeamController
{
    public function index(#[CurrentUser] User $user): JsonResponse
    {
        $counts = ['members', ...$user->mayRead('tickets') ? ['tickets'] : []];
        $teams = Team::query()->withCount($counts)->orderBy('name')->get();

        return response()->json([
            'data' => $teams->map(fn (Team $team) => TeamData::from($team)->additional([
                'members_count' => $team->members_count,
                ...$user->mayRead('tickets') ? ['tickets_count' => $team->tickets_count] : [],
            ])),
            'meta' => ['count' => $teams->count()],
        ]);
    }

    /**
     * One team, with who is in it and how fast it answers. wrap() would put these two beside `data`, not in it.
     */
    public function show(Team $team): JsonResponse
    {
        return response()->json(['data' => TeamData::from($team)->additional([
            'members' => MemberData::allOf($team),
            'service_level' => $team->serviceLevel === null ? null : new ServiceLevelResource($team->serviceLevel),
        ])]);
    }

    public function store(SaveTeamRequest $request): TeamData
    {
        $team = Taken::orWrite('name', fn () => Team::query()->create($request->columns()));

        return TeamData::from($team->refresh())->wrap('data');
    }

    public function update(SaveTeamRequest $request, Team $team): TeamData
    {
        Taken::orWrite('name', fn () => $team->update($request->columns()));

        return TeamData::from($team)->wrap('data');
    }

    /**
     * What was said lately about any of the tickets of a team.
     */
    public function comments(Team $team): AnonymousResourceCollection
    {
        return CommentResource::collection($team->comments()->with('ticket')->latest('comments.id')->limit(50)->get());
    }
}
