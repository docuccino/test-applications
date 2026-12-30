<?php

declare(strict_types=1);

namespace App\Policies;

use App\Enums\Scope;
use App\Models\Article;
use App\Models\Attachment;
use App\Models\Comment;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Auth\Access\Response;
use Illuminate\Support\Facades\Gate;

/**
 * A file is as visible, and as much in somebody's hands, as what it hangs on.
 */
final class AttachmentPolicy
{
    public function view(User $user, Attachment $attachment): Response
    {
        $owner = $attachment->attachable;

        return match (true) {
            $owner instanceof Ticket => Response::allow(),
            $owner instanceof Comment && $owner->ticket !== null => Response::allow(),
            $owner instanceof Article => Gate::forUser($user)->inspect('view', $owner),
            default => Response::denyAsNotFound(),
        };
    }

    public function delete(User $user, Attachment $attachment): Response
    {
        $visible = $this->view($user, $attachment);
        if ($visible->denied()) {
            return $visible;
        }

        // The route asks for the scope of a ticket, and this file is part of an article.
        return $attachment->attachable instanceof Article && ! $user->tokenCan(Scope::ArticlesWrite->value)
            ? Response::deny('Invalid scope provided.')
            : Gate::forUser($user)->inspect('update', $attachment->attachable);
    }
}
