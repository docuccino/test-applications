<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\DeviceKind;
use App\Enums\Scope;
use App\Http\Requests\StoreDeviceRequest;
use App\Http\Requests\UpdateDeviceRequest;
use App\Http\Resources\DeviceCollection;
use App\Http\Resources\DeviceResource;
use App\Models\Device;
use App\Models\User;
use App\Support\Cursors;
use App\Support\LenientQuery;
use App\Support\StoredFiles;
use App\Support\Taken;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;

final class DeviceController
{
    /**
     * The devices by serial number, a cursor at a time. A filter that makes no sense is left out.
     */
    public function index(Request $request): DeviceCollection
    {
        $query = new LenientQuery($request);
        $kinds = $query->enums('kind', DeviceKind::class);
        $topic = $query->text('topic');
        $size = $query->number('per_page', 2);
        $order = strtolower($query->text('order', 'asc'));
        abort_unless($order === 'asc' || $order === 'desc', 400, 'The direction is asc or desc.');

        return new DeviceCollection(
            Device::query()
                ->with(['maker', 'topics'])
                ->when($kinds !== [], fn ($devices) => $devices->whereIn('kind', $kinds))
                ->when($topic !== '', fn ($devices) => $devices->whereRelation('topics', 'name', $topic))
                ->when($query->text('in_service') !== '', fn ($devices) => $devices->where('in_service', $request->boolean('in_service')))
                ->orderBy('devices.serial_number', $order)
                ->cursorPaginate($size >= 1 && $size <= 100 ? $size : 2, cursor: Cursors::clean($request->query('cursor'), 'devices.serial_number'))
                ->withQueryString(),
        );
    }

    public function show(#[CurrentUser] User $user, Device $device): JsonResponse
    {
        $device->load(['maker', 'storeroom', 'firstInspection', 'topics']);
        if ($user->tokenCan(Scope::Loans->value)) {
            $device->load('currentLoan');
        }

        return (new DeviceResource($device))->response()->setLastModified($device->updated_at);
    }

    public function store(StoreDeviceRequest $request): JsonResponse
    {
        $device = Taken::orWrite('serial_number', fn () => Device::query()->create($request->fields()));

        return (new DeviceResource($device))->response()->header('Location', route('v2.devices.show', $device));
    }

    public function update(UpdateDeviceRequest $request, Device $device): DeviceResource
    {
        $device->update($request->validated());

        return new DeviceResource($device);
    }

    /**
     * Remove a device, unless somebody has it on loan or will have.
     */
    public function destroy(Device $device): Response
    {
        DB::transaction(function () use ($device): void {
            // Nobody can borrow it from here on. See LoanController.
            $device = Device::query()->lockForUpdate()->findOrFail($device->id);
            // One that has yet to begin counts too. Not to whom, because the token may not read loans.
            abort_if($device->loans()->where('due_on', '>=', today())->exists(), 409, 'The device is on loan, or will be soon.');
            $device->delete();
            StoredFiles::deleteAfter('local', $device->photo_path);
        });

        return response()->noContent();
    }
}
