<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Requests\UpdateMakerRequest;
use App\Http\Resources\DeviceResource;
use App\Http\Resources\MakerCollection;
use App\Http\Resources\MakerDetailsResource;
use App\Http\Resources\MakerLookup;
use App\Models\Device;
use App\Models\Maker;
use App\Queries\MakerQuery;
use Illuminate\Http\Request;
use Illuminate\Routing\Attributes\Controllers\Authorize;
use Illuminate\Support\Collection;
use Illuminate\Validation\Rule;

/**
 * Who makes the devices, for the people who order them.
 */
final class MakerController
{
    public function index(): MakerCollection
    {
        return new MakerCollection(MakerQuery::forList()->simplePaginate(3)->withQueryString());
    }

    /**
     * Those that a client names, all at once, each under its id.
     */
    public function lookUp(Request $request): MakerLookup
    {
        $request->validate(['ids' => ['required', 'list', 'max:50'], 'ids.*' => ['integer', 'distinct', Rule::exists(Maker::class, 'id')]]);

        return new MakerLookup(Maker::query()->whereKey($request->array('ids'))->orderBy('id')->get()->keyBy('id'));
    }

    /**
     * A maker, with what the helpdesk has of it added up.
     */
    public function show(Maker $maker): MakerDetailsResource
    {
        return new MakerDetailsResource(MakerQuery::forOne($maker)->firstOrFail());
    }

    #[Authorize('update', 'maker')]
    public function update(UpdateMakerRequest $request, Maker $maker): MakerDetailsResource
    {
        $maker->update($request->validated());

        return new MakerDetailsResource($maker);
    }

    /**
     * The names of what is in use. This hardly ever changes, so a client may keep it.
     *
     * @return Collection<array-key, mixed>
     */
    public function deployed(Maker $maker): Collection
    {
        return $maker->deployed()->orderBy('name')->pluck('name');
    }

    /**
     * The device with the number on its sticker. Laravel looks for it among those of the maker.
     */
    public function device(Maker $maker, Device $device): DeviceResource
    {
        return new DeviceResource($device->load('storeroom'));
    }
}
