<?php

declare(strict_types=1);

namespace App\Policies;

use App\Models\User;
use App\Models\Visit;
use Illuminate\Auth\Access\Response;

/**
 * A visit is of the technician who planned it. Administrators can change every one.
 */
final class VisitPolicy
{
    public function delete(User $user, Visit $visit): Response
    {
        return $user->is_admin || $visit->technician_id === $user->id
            ? Response::allow()
            : Response::deny('This is the visit of somebody else.');
    }

    /**
     * To say how it went.
     */
    public function close(User $user, Visit $visit): Response
    {
        $mine = $this->delete($user, $visit);

        return $mine->allowed() && $visit->starts_at->isFuture()
            ? Response::denyWithStatus(409, 'This visit has not begun yet.')
            : $mine;
    }
}
