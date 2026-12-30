<?php

declare(strict_types=1);

namespace App\Policies;

use App\Enums\Role;
use App\Models\User;
use Illuminate\Auth\Access\Response;

/**
 * Who handles money handles all of it. So the routes of billing all ask for `viewAny`.
 */
final class InvoicePolicy
{
    public function viewAny(User $user): Response
    {
        return $user->is_admin || $user->role === Role::Billing
            ? Response::allow()
            : Response::deny('Ask the billing team for access.');
    }
}
