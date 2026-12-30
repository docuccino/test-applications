<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\ArticleStatus;
use App\Http\Requests\ContactRequest;
use App\Models\Article;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Contracts\View\View;
use Illuminate\Http\RedirectResponse;
use Illuminate\Support\Facades\Log;

/**
 * The few pages that links in answers and mails lead to.
 */
final class PageController
{
    /**
     * A published article on the public site.
     */
    public function article(string $article): View
    {
        return view('pages.article', [
            'article' => Article::query()->where('status', ArticleStatus::Published)->where('slug', $article)->with('category')->firstOrFail(),
        ]);
    }

    /**
     * People see their own account. A guest signs in first, and then comes back here.
     */
    public function account(#[CurrentUser] User $user): View
    {
        return view('pages.account', ['user' => $user]);
    }

    public function contact(ContactRequest $request): RedirectResponse
    {
        Log::info('message from the contact page', ['length' => $request->string('message')->length()]);

        return to_route('contact', status: 303)->with('status', 'Thank you. We will answer soon.');
    }
}
