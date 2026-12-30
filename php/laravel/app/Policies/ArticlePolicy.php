<?php

declare(strict_types=1);

namespace App\Policies;

use App\Enums\Scope;
use App\Models\Article;
use App\Models\User;
use Illuminate\Auth\Access\Response;

final class ArticlePolicy
{
    /**
     * Anybody reads a published article, and only the staff who write them read the others.
     * To everybody else there is no such article.
     */
    public function view(?User $user, Article $article): Response
    {
        $writes = $user !== null
            && $user->isStaff()
            && $user->suspended_at === null
            && $user->tokenCan(Scope::ArticlesWrite->value);

        return $article->isPublished() || $writes ? Response::allow() : Response::denyAsNotFound();
    }

    public function update(User $user, Article $article): Response
    {
        return $user->is_admin || $user->id === $article->user_id
            ? Response::allow()
            : Response::deny('Only the author can change this article.');
    }

    public function delete(User $user, Article $article): Response
    {
        return $this->update($user, $article);
    }
}
