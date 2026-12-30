<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Resources\DeviceCardCollection;
use App\Http\Resources\DeviceCardResource;
use App\Models\Device;
use App\Support\LenientQuery;
use Illuminate\Http\Request;

/**
 * The devices for clients of the first version.
 */
final class DeviceCardController
{
    /**
     * The devices by name. The number of the page is in `p`.
     */
    public function index(Request $request): DeviceCardCollection
    {
        $query = new LenientQuery($request);
        $kind = $query->text('kind');

        return new DeviceCardCollection(
            Device::query()
                ->with('maker')
                ->when($kind !== '', fn ($devices) => $devices->where('kind', $kind))
                ->orderBy('name')
                ->orderBy('id')
                ->paginate(min(max($query->number('per_page', 2), 1), 50), pageName: 'p')
                ->onEachSide(1)
                ->appends(array_filter(['kind' => $kind])),
        );
    }

    public function show(string $serial): DeviceCardResource
    {
        return new DeviceCardResource(Device::query()->with('maker')->where('serial_number', $serial)->firstOrFail());
    }
}
