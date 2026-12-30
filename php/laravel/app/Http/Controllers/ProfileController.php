<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\ProfileChange;
use App\Data\TeamData;
use App\Data\UserData;
use App\Models\User;
use App\Support\Taken;
use Illuminate\Container\Attributes\CurrentUser;
use Spatie\LaravelData\Optional;

final class ProfileController
{
    /**
     * The signed-in user, their teams and how much work they have.
     */
    public function show(#[CurrentUser] User $user): UserData
    {
        return UserData::from($user)->additional([
            'teams' => TeamData::collect($user->teams()->orderBy('name')->get()->all()),
            'assigned_tickets_count' => $user->assignedTickets()->count(),
        ]);
    }

    public function update(#[CurrentUser] User $user, ProfileChange $data): UserData
    {
        $changes = [
            'name' => $data->name,
            'email' => $data->email,
            'timezone' => $data->timezone,
            'preferences' => $data->preferences,
        ];
        $user->fill(array_filter($changes, fn (mixed $change) => ! $change instanceof Optional));
        if ($user->isDirty('email')) {
            $user->email_verified_at = null;
            Taken::orWrite('email', fn () => $user->writeIfUnchanged($user->save(...)));
        } else {
            $user->save();
        }

        return UserData::from($user);
    }
}
