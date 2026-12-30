<?php

declare(strict_types=1);

namespace App\Policies;

use App\Enums\WorkOrderState;
use App\Models\User;
use App\Models\WorkOrder;
use Illuminate\Auth\Access\Response;

final class WorkOrderPolicy
{
    /**
     * An administrator can also mend what is wrong in the books.
     */
    public function before(User $user): ?bool
    {
        return $user->is_admin ? true : null;
    }

    public function update(User $user, WorkOrder $order): Response
    {
        return match (true) {
            $order->technician_id !== null && $order->technician_id !== $user->id => Response::deny('Somebody else has this repair.'),
            in_array($order->state, [WorkOrderState::Finished, WorkOrderState::Abandoned], true) => Response::denyWithStatus(409, 'This repair is over.'),
            default => Response::allow(),
        };
    }

    public function delete(User $user, WorkOrder $order): Response
    {
        return $this->update($user, $order);
    }
}
