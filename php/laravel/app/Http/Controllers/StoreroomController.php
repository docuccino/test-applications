<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\ReplaceSensorRequest;
use App\Http\Requests\StoreroomSettingsRequest;
use App\Http\Resources\StoreroomResource;
use App\Models\Storeroom;
use Illuminate\Http\JsonResponse;

final class StoreroomController
{
    /**
     * The storerooms by floor. A floor below the ground has a minus.
     */
    public function index(): JsonResponse
    {
        $floors = Storeroom::query()->orderBy('floor')->orderBy('name')->get()
            ->groupBy('floor')
            ->map(fn ($storerooms) => StoreroomResource::collection($storerooms));

        // With only the floors 0 and 1 it would be a JSON array.
        return response()->json((object) $floors->all());
    }

    public function show(Storeroom $storeroom): StoreroomResource
    {
        return new StoreroomResource($storeroom);
    }

    /**
     * Record the sensor that measures a storeroom.
     */
    public function replaceSensor(ReplaceSensorRequest $request, Storeroom $storeroom): StoreroomResource
    {
        $extra = $request->extra();
        $storeroom->forceFill([
            'sensor_address' => $request->string('address')->toString(),
            'calibration' => $request->calibration(),
            'settings' => $extra === null ? $storeroom->settings : [...$storeroom->settings, 'sensor' => $extra],
        ])->save();

        return new StoreroomResource($storeroom);
    }

    /**
     * Set whatever the panel on the wall sent.
     */
    public function configure(StoreroomSettingsRequest $request, Storeroom $storeroom): JsonResponse
    {
        $storeroom->forceFill(['settings' => $request->settings()])->save();

        return response()->json($storeroom->settings);
    }
}
