<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\SaveServiceLevelRequest;
use App\Http\Resources\ServiceLevelResource;
use App\Models\Team;

final class ServiceLevelController
{
    public function show(Team $team): ServiceLevelResource
    {
        return new ServiceLevelResource($team->serviceLevel()->firstOrFail());
    }

    /**
     * Set what a team promises. The first time, the answer is a 201.
     */
    public function update(SaveServiceLevelRequest $request, Team $team): ServiceLevelResource
    {
        return new ServiceLevelResource($team->serviceLevel()->updateOrCreate([], [
            'first_response_minutes' => $request->integer('first_response_minutes'),
            'resolution_minutes' => $request->validated('resolution_minutes'),
            'business_hours' => $request->validated('business_hours') ?? true,
        ]));
    }
}
