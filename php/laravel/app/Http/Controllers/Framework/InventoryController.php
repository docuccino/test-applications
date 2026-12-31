<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Resources\JsonApi\DeviceResource;
use App\Models\Device;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

/**
 * The devices for programs that keep an inventory, which read JSON:API.
 */
final class InventoryController
{
    public function index(Request $request): AnonymousResourceCollection
    {
        $request->validate(['per_page' => ['sometimes', 'integer', 'between:1,100']]);

        return DeviceResource::collection(Device::query()->with(['maker', 'storeroom'])->orderBy('serial_number')->paginate($request->integer('per_page', 25))->withQueryString());
    }

    public function show(Device $device): DeviceResource
    {
        return new DeviceResource($device->load(['maker', 'storeroom']));
    }
}
