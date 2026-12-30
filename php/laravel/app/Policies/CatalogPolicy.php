<?php

declare(strict_types=1);

namespace App\Policies;

use App\Models\Maker;
use App\Models\User;
use Illuminate\Auth\Access\Response;

/**
 * The lists that devices are described with. The routes only let technicians in.
 */
final class CatalogPolicy
{
    public function update(User $user, Maker $maker): Response
    {
        return $maker->closed_on === null || $user->is_admin
            ? Response::allow()
            : Response::deny('Only an administrator can change a maker that has closed.');
    }
}
