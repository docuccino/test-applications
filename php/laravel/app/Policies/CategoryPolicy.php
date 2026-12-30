<?php

declare(strict_types=1);

namespace App\Policies;

use App\Models\User;

/**
 * Everybody reads the categories. Only administrators change them.
 */
final class CategoryPolicy
{
    public function create(User $user): bool
    {
        return $user->is_admin;
    }

    public function update(User $user): bool
    {
        return $user->is_admin;
    }

    public function delete(User $user): bool
    {
        return $user->is_admin;
    }
}
