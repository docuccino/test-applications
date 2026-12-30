<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Data\UserData;
use App\Enums\Role;
use App\Http\Requests\RegistrationRequest;
use App\Models\User;
use App\Support\Taken;
use Illuminate\Auth\Events\Registered;
use Illuminate\Http\JsonResponse;

final class RegistrationController
{
    /**
     * Sign somebody up as a customer. Laravel hears of it, and sends the link that verifies the address.
     */
    public function store(RegistrationRequest $request): JsonResponse
    {
        $user = new User($request->safe(['name', 'email', 'password']));
        $user->role = Role::Customer;
        $user->timezone = 'UTC';
        $user->is_admin = false;
        Taken::orWrite('email', $user->save(...));

        // The account is there, with or without the mail, which can be sent again.
        rescue(fn () => event(new Registered($user)));

        return response()->json(UserData::from($user), 201);
    }
}
