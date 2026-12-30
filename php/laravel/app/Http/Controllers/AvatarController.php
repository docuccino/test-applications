<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\NewAvatar;
use App\Models\User;
use App\Support\StoredFiles;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Storage;

final class AvatarController
{
    public function store(#[CurrentUser] User $user, NewAvatar $data): JsonResponse
    {
        $path = $data->avatar->store('avatars', 'public') ?: abort(500);
        StoredFiles::orUndo('public', [$path], function () use ($user, $path): void {
            // A second picture waits here, so that it finds and deletes this one.
            $old = User::query()->lockForUpdate()->findOrFail($user->id)->avatar_path;
            $user->forceFill(['avatar_path' => $path])->save();
            StoredFiles::deleteAfter('public', $old);
        });

        return response()->json(['url' => url(Storage::disk('public')->url($path))], 201);
    }
}
