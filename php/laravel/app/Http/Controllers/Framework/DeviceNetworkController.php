<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Requests\SaveNetworkRequest;
use App\Http\Resources\DeviceNetworkResource;
use App\Models\Device;
use App\Models\DeviceNetwork;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Http\Response;

/**
 * How a device is connected. There is one for each device, or none, so it has no id in the path.
 */
final class DeviceNetworkController
{
    public function show(Device $device): DeviceNetworkResource
    {
        return new DeviceNetworkResource($device->network()->firstOrFail());
    }

    public function store(SaveNetworkRequest $request, Device $device): DeviceNetworkResource
    {
        try {
            return new DeviceNetworkResource($device->network()->create($request->validated()));
        } catch (UniqueConstraintViolationException) {
            abort(409, 'This device is connected already.');
        }
    }

    public function update(SaveNetworkRequest $request, Device $device): DeviceNetworkResource
    {
        $network = $device->network()->firstOrFail();
        // A PUT has all of it, so what is not there goes back to how it begins.
        $rest = $request->isMethod('PUT') ? (new DeviceNetwork)->only('name_servers', 'vlan') : [];
        $network->update([...$rest, ...$request->validated()]);

        return new DeviceNetworkResource($network);
    }

    public function destroy(Device $device): Response
    {
        $device->network()->firstOrFail()->delete();

        return response()->noContent();
    }
}
