<?php

declare(strict_types=1);

namespace App\Policies;

use App\Enums\Role;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Auth\Access\Response;

final class TicketPolicy
{
    /**
     * An agent changes their own tickets and those that nobody has yet. A supervisor changes all of them.
     */
    public function update(User $user, Ticket $ticket): bool
    {
        return $user->isStaff()
            && ($this->supervises($user) || $ticket->assignee_id === null || $ticket->assignee_id === $user->id);
    }

    public function delete(User $user): Response
    {
        return $this->supervises($user) ? Response::allow() : Response::deny('Only a supervisor can delete a ticket.');
    }

    public function restore(User $user): Response
    {
        return $this->delete($user);
    }

    private function supervises(User $user): bool
    {
        return $user->is_admin || $user->role === Role::Supervisor;
    }
}
