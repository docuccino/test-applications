<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StorePhotoRequest;
use App\Models\Device;
use App\Support\StoredFiles;
use Illuminate\Contracts\Filesystem\Filesystem;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\ValidationException;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

/**
 * Photographs of the devices. Somebody sent them, so a browser must not run what is in them.
 */
final class DevicePhotoController
{
    private const array HARMLESS = ['Content-Security-Policy' => "sandbox; default-src 'none'"];

    public function show(Request $request, Device $device): BinaryFileResponse
    {
        abort_if($device->photo_path === null, 404);
        $size = self::disk()->size($device->photo_path);
        // Without this, a range after the end gets an empty answer that does not say why.
        abort_if(self::firstByte($request) >= $size, 416, 'The photograph is shorter than that.', ['Content-Range' => "bytes */{$size}"]);

        return response()
            ->file(self::disk()->path($device->photo_path), self::HARMLESS)
            ->setContentDisposition('inline', basename($device->photo_path))
            ->setPrivate()
            ->setMaxAge(3600);
    }

    public function download(Device $device): BinaryFileResponse
    {
        abort_if($device->photo_path === null, 404, __(':device has not been photographed.', ['device' => $device->name]));
        $name = $device->serial_number.'.'.pathinfo($device->photo_path, PATHINFO_EXTENSION);

        return response()->download(self::disk()->path($device->photo_path), $name, self::HARMLESS)->setPrivate();
    }

    /**
     * Keep a new photograph, with close-ups and notes.
     */
    public function store(StorePhotoRequest $request, Device $device): JsonResponse
    {
        /** @var UploadedFile $photo */
        $photo = $request->file('photo');
        /** @var list<UploadedFile> $details */
        $details = $request->file('details') ?? [];
        // Every photograph has a name of its own, so that deleting the old one never takes the new one.
        $path = $photo->store('devices', 'local') ?: abort(500);
        StoredFiles::orUndo('local', [$path], function () use ($request, $device, $path): void {
            // A second photograph waits here, so that it finds this one.
            $device = Device::query()->lockForUpdate()->findOrFail($device->id);
            $old = $device->photo_path;
            throw_if($old !== null && ! $request->boolean('replaces'), ValidationException::withMessages(['replaces' => __('This device already has a photograph.')]));

            $device->forceFill(['photo_path' => $path])->save();
            StoredFiles::deleteAfter('local', $old);
        });

        return response()->json([
            'path' => $path,
            'bytes' => $photo->getSize(),
            'type' => $photo->getMimeType(),
            'details' => array_map(fn (UploadedFile $file) => $file->getClientOriginalName(), $details),
            'notes' => $request->hasFile('notes'),
            'caption' => $request->string('caption'),
        ], 201);
    }

    private static function disk(): Filesystem
    {
        return Storage::disk('local');
    }

    private static function firstByte(Request $request): int
    {
        return preg_match('/^bytes=(\d{1,18})-/', (string) $request->header('Range'), $match) === 1 ? (int) $match[1] : 0;
    }
}
