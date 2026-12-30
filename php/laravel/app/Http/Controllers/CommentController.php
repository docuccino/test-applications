<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreCommentRequest;
use App\Http\Requests\UpdateCommentRequest;
use App\Http\Resources\CommentResource;
use App\Models\Comment;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\Pagination\Paginator;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;

/**
 * The conversation about a ticket, for the staff.
 */
final class CommentController
{
    /**
     * @return Paginator<int, CommentResource>
     */
    public function index(Ticket $ticket): Paginator
    {
        return $ticket->comments()->with('author')->oldest('id')
            ->simplePaginate(20)
            ->through(fn (Comment $comment) => new CommentResource($comment));
    }

    public function show(Ticket $ticket, Comment $comment): CommentResource
    {
        return new CommentResource($comment->load('author', 'attachments'));
    }

    public function store(#[CurrentUser] User $user, StoreCommentRequest $request, Ticket $ticket): CommentResource
    {
        $comment = $ticket->comments()->make($request->validated());
        $comment->author()->associate($user)->save();

        return new CommentResource($comment);
    }

    public function update(UpdateCommentRequest $request, Comment $comment): CommentResource
    {
        $comment->update($request->validated());

        return new CommentResource($comment);
    }

    public function destroy(Comment $comment): Response
    {
        Gate::authorize('delete', $comment);
        DB::transaction(function () use ($comment) {
            $comment->attachments->each->delete();
            $comment->delete();
        });

        return response()->noContent();
    }
}
