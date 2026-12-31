<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\LookUpDevicesRequest;
use App\Models\Device;
use App\Support\Cursors;
use Illuminate\Http\JsonResponse;
use Illuminate\Validation\ValidationException;

/**
 * Finds devices by words in the name. The words, and the cursor, come in the body, because screens send long lists of them.
 */
final class LookUpDevices
{
    public function __invoke(LookUpDevicesRequest $request): JsonResponse
    {
        $cursor = $request->string('cursor')->toString();
        throw_unless($cursor === '' || Cursors::isGood($cursor, 'devices.serial_number'), ValidationException::withMessages(['cursor' => __('The cursor is invalid.')]));

        /** @var list<string> $terms */
        $terms = $request->array('terms');
        $devices = Device::query()
            ->select(['id', 'name', 'serial_number'])
            ->when($terms !== [], fn ($devices) => $devices->where(function ($any) use ($terms): void {
                foreach ($terms as $term) {
                    $any->orWhereLike('name', "%{$term}%");
                }
            }))
            ->orderBy('devices.serial_number')
            ->cursorPaginate(min(max($request->integer('per_page'), 1), 100), cursor: $cursor);

        return response()->json($devices->through(fn (Device $device) => $device->setVisible(['id', 'name'])));
    }
}
