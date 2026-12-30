<?php

declare(strict_types=1);

use App\Enums\Component;
use App\Enums\Scope;
use App\Http\Controllers\ArticleController;
use App\Http\Controllers\ArticleVoteController;
use App\Http\Controllers\AssigneeController;
use App\Http\Controllers\AttachmentController;
use App\Http\Controllers\AvatarController;
use App\Http\Controllers\CategoryController;
use App\Http\Controllers\CommentController;
use App\Http\Controllers\CoverController;
use App\Http\Controllers\CreditChargeController;
use App\Http\Controllers\CreditController;
use App\Http\Controllers\CreditStatementController;
use App\Http\Controllers\CustomerController;
use App\Http\Controllers\InvoiceController;
use App\Http\Controllers\LegacyBalanceController;
use App\Http\Controllers\MemberController;
use App\Http\Controllers\PartnerController;
use App\Http\Controllers\PasswordController;
use App\Http\Controllers\PaymentController;
use App\Http\Controllers\ProfileController;
use App\Http\Controllers\PublicationController;
use App\Http\Controllers\RateController;
use App\Http\Controllers\RatingController;
use App\Http\Controllers\ReceiveEmail;
use App\Http\Controllers\ReceivePaymentEvent;
use App\Http\Controllers\ReportController;
use App\Http\Controllers\ResolutionController;
use App\Http\Controllers\SearchController;
use App\Http\Controllers\ServiceLevelController;
use App\Http\Controllers\StatementController;
use App\Http\Controllers\StatusController;
use App\Http\Controllers\TagController;
use App\Http\Controllers\TeamController;
use App\Http\Controllers\TicketController;
use App\Http\Controllers\TicketExportController;
use App\Http\Controllers\TicketImportController;
use App\Http\Controllers\TicketTagController;
use App\Http\Controllers\TokenController;
use App\Http\Controllers\TransitionController;
use App\Http\Controllers\UserController;
use App\Http\Controllers\WebhookController;
use App\Http\Middleware\Envelope;
use App\Http\Middleware\OpenBetween;
use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireAdmin;
use App\Http\Middleware\RequireBilling;
use App\Http\Middleware\RequireKey;
use App\Http\Middleware\RequirePartner;
use App\Http\Middleware\RequireScope;
use App\Http\Middleware\RequireSignature;
use App\Http\Middleware\RequireStaff;
use Illuminate\Support\Facades\Route;

Route::get('version', fn () => ['name' => 'Helpdesk API', 'version' => '2026-11-01'])->name('version');
Route::get('ping', fn () => response('pong')->header('Content-Type', 'text/plain'))->name('ping');
Route::get('status', [StatusController::class, 'index'])->name('status.index');
Route::get('status/{component}', [StatusController::class, 'show'])->whereIn('component', Component::cases())->name('status.show');

Route::post('tokens', [TokenController::class, 'store'])->middleware('throttle:sign-in')->name('tokens.store');

Route::apiResource('articles', ArticleController::class)->only(['index', 'show']);
Route::get('articles/{article}/cover', [CoverController::class, 'show'])->name('articles.cover.show');
Route::post('articles/{article}/votes', [ArticleVoteController::class, 'store'])->middleware('throttle:votes')->name('articles.votes');
Route::get('categories', [CategoryController::class, 'index'])->name('categories.index');
Route::get('categories/{category}/articles', [CategoryController::class, 'articles'])->whereNumber('category')->name('categories.articles');

Route::get('rates/{currency}', [RateController::class, 'show'])->name('rates.show');

// The mail server and the card machines have one key together.
Route::middleware(RequireKey::class)->group(function () {
    Route::post('inbound/emails', ReceiveEmail::class)->name('inbound.emails');
    Route::post('terminals/{credit}/charges', [CreditChargeController::class, 'store'])
        ->whereNumber('credit')
        ->middleware(OpenBetween::hours(8, 20))
        ->name('terminals.charges.store');
    Route::get('legacy/credits/{credit}/balance', [LegacyBalanceController::class, 'show'])->whereNumber('credit')->name('legacy.credits.balance');
});

Route::post('inbound/payments', ReceivePaymentEvent::class)->middleware(RequireSignature::class)->name('inbound.payments');

/*
 * Everything below is for the staff. Each route names the scopes, one of which a token needs.
 */
Route::middleware(['auth:sanctum', RequireActive::class, RequireStaff::class])->group(function () {
    Route::middleware(RequireScope::any(Scope::Account))->group(function () {
        Route::apiResource('tokens', TokenController::class)->only(['index', 'destroy']);

        Route::get('profile', [ProfileController::class, 'show'])->name('profile.show');
        Route::match(['put', 'patch'], 'profile', [ProfileController::class, 'update'])->middleware('throttle:password-guesses')->name('profile.update');
        Route::put('profile/password', [PasswordController::class, 'update'])->middleware('throttle:password-guesses')->name('profile.password');
        Route::post('profile/avatar', [AvatarController::class, 'store'])->name('profile.avatar');
    });

    Route::middleware(RequireScope::any(...Scope::toRead('tickets')))->group(function () {
        Route::get('tickets', [TicketController::class, 'index'])->name('tickets.index');
        Route::get('tickets/export', [TicketExportController::class, 'show'])->name('tickets.export');
        Route::get('tickets/progress', [TicketExportController::class, 'progress'])->name('tickets.progress');
        Route::get('tickets/{ticket}', [TicketController::class, 'show'])->whereNumber('ticket')->name('tickets.show');
        Route::get('tickets/{ticket}/comments', [CommentController::class, 'index'])->whereNumber('ticket')->name('tickets.comments.index');
        Route::get('tickets/{ticket}/comments/{comment}', [CommentController::class, 'show'])->whereNumber('ticket')->scopeBindings()->name('tickets.comments.show');
        Route::get('tickets/{ticket}/rating', [RatingController::class, 'show'])->whereNumber('ticket')->name('tickets.rating.show');
        Route::get('teams/{team:slug}/comments', [TeamController::class, 'comments'])->name('teams.comments');
        Route::get('tags', [TagController::class, 'index'])->name('tags.index');
        Route::get('attachments/{attachment}', [AttachmentController::class, 'show'])->whereUuid('attachment')->name('attachments.show');
        Route::get('references/{reference}', [TicketController::class, 'byReference'])->where('reference', 'HD-[0-9]{6,}')->name('tickets.reference');
    });

    Route::middleware(RequireScope::any(Scope::TicketsWrite))->group(function () {
        Route::post('tickets', [TicketController::class, 'store'])->name('tickets.store');
        Route::post('tickets/import', [TicketImportController::class, 'store'])->name('tickets.import');
        Route::post('tickets/resolutions', [ResolutionController::class, 'store'])->name('tickets.resolve');
        Route::patch('tickets/{ticket}', [TicketController::class, 'update'])->name('tickets.update');
        Route::delete('tickets/{ticket}', [TicketController::class, 'destroy'])->name('tickets.destroy');
        Route::post('tickets/{ticket}/restore', [TicketController::class, 'restore'])->withTrashed()->name('tickets.restore');
        Route::put('tickets/{ticket}/assignee', [AssigneeController::class, 'update'])->name('tickets.assign');
        Route::delete('tickets/{ticket}/assignee', [AssigneeController::class, 'destroy'])->name('tickets.unassign');
        Route::post('tickets/{ticket}/transitions', [TransitionController::class, 'store'])->name('tickets.move');
        Route::put('tickets/{ticket}/tags', [TicketTagController::class, 'update'])->name('tickets.tags');
        Route::post('tickets/{ticket}/comments', [CommentController::class, 'store'])->name('tickets.comments.store');
        Route::post('tickets/{ticket}/attachments', [AttachmentController::class, 'store'])->name('tickets.attachments.store');
        Route::post('tickets/{ticket}/rating', [RatingController::class, 'store'])->name('tickets.rating.store');
        Route::patch('comments/{comment}', [CommentController::class, 'update'])->name('comments.update');
        Route::delete('comments/{comment}', [CommentController::class, 'destroy'])->name('comments.destroy');
        Route::apiResource('tags', TagController::class)->only(['store', 'destroy']);
        Route::delete('attachments/{attachment}', [AttachmentController::class, 'destroy'])->whereUuid('attachment')->name('attachments.destroy');
    });

    Route::middleware(RequireScope::any(...Scope::toRead('customers')))->group(function () {
        Route::apiResource('customers', CustomerController::class)->only(['index', 'show']);
        Route::get('customers/{customer}/statement', [StatementController::class, 'show'])
            ->middleware([RequireScope::any(...Scope::toRead('billing')), RequireBilling::class])
            ->name('customers.statement');
    });
    Route::apiResource('customers', CustomerController::class)->except(['index', 'show'])->middleware(RequireScope::any(Scope::CustomersWrite));

    Route::middleware(RequireScope::any(...Scope::toRead('teams')))->group(function () {
        Route::get('teams', [TeamController::class, 'index'])->name('teams.index');
        Route::get('teams/{team:slug}', [TeamController::class, 'show'])->name('teams.show');
        Route::get('teams/{team:slug}/members', [MemberController::class, 'index'])->name('teams.members.index');
        Route::get('teams/{team:slug}/service-level', [ServiceLevelController::class, 'show'])->name('teams.service-level.show');
    });
    Route::middleware(RequireScope::any(Scope::TeamsWrite))->group(function () {
        Route::post('teams', [TeamController::class, 'store'])->name('teams.store');
        Route::patch('teams/{team:slug}', [TeamController::class, 'update'])->name('teams.update');
        Route::post('teams/{team:slug}/members', [MemberController::class, 'store'])->name('teams.members.store');
        Route::delete('teams/{team:slug}/members/{user}', [MemberController::class, 'destroy'])->name('teams.members.destroy');
        Route::match(['put', 'patch'], 'teams/{team:slug}/service-level', [ServiceLevelController::class, 'update'])->name('teams.service-level.update');
    });

    // The answer has only what the token may read. See SearchController.
    Route::get('search', [SearchController::class, 'show'])
        ->middleware(RequireScope::any(...Scope::toRead('tickets'), ...Scope::toRead('customers')))
        ->name('search');

    Route::middleware([RequireScope::any(...Scope::toRead('billing')), RequireBilling::class])->group(function () {
        Route::apiResource('invoices', InvoiceController::class)->only(['index', 'show']);
        Route::get('invoices/{invoice}/download', [InvoiceController::class, 'download'])->name('invoices.download');
        Route::get('credits/{credit}', [CreditController::class, 'show'])->whereNumber('credit')->name('credits.show');
        Route::get('credits/{credit}/statements/{month}', [CreditStatementController::class, 'show'])->whereNumber('credit')->name('credits.statements.show');
    });
    Route::middleware([RequireScope::any(Scope::BillingWrite), RequireBilling::class])->group(function () {
        Route::apiResource('invoices', InvoiceController::class)->only(['store', 'destroy']);
        Route::post('invoices/{invoice}/payments', [PaymentController::class, 'store'])->name('invoices.payments.store');
        Route::apiResource('credits', CreditController::class)->only(['store', 'destroy'])->whereNumber('credit');
        Route::post('credits/{credit}/charges', [CreditChargeController::class, 'store'])->whereNumber('credit')->name('credits.charges.store');
    });

    Route::middleware(RequireScope::any(Scope::WebhooksManage, Scope::Admin))->group(function () {
        Route::apiResource('webhooks', WebhookController::class)->except('show')->whereNumber('webhook');
        Route::post('webhooks/{webhook}/deliveries', [WebhookController::class, 'test'])
            ->whereNumber('webhook')
            ->middleware('throttle:deliveries')
            ->name('webhooks.deliveries.store');
    });

    Route::prefix('admin')->name('admin.')->middleware([RequireAdmin::class, RequireScope::any(Scope::Admin)])->group(function () {
        Route::get('users', [UserController::class, 'index'])->name('users.index');
        Route::put('users/{user}/role', [UserController::class, 'changeRole'])->whereNumber('user')->name('users.role');
        Route::post('users/{user}/suspension', [UserController::class, 'suspend'])->whereNumber('user')->name('users.suspend');
        Route::get('reports/volume', [ReportController::class, 'volume'])->name('reports.volume');
        Route::get('reports/workload', [ReportController::class, 'workload'])->name('reports.workload');
        Route::get('reports/satisfaction', [ReportController::class, 'satisfaction'])->name('reports.satisfaction');
    });

    Route::middleware(RequireScope::any(Scope::ArticlesWrite))->group(function () {
        Route::apiResource('articles', ArticleController::class)->except(['index', 'show']);
        Route::post('articles/{article}/publication', [PublicationController::class, 'store'])->name('articles.publish');
        Route::delete('articles/{article}/publication', [PublicationController::class, 'destroy'])->name('articles.withdraw');
        Route::post('articles/{article}/cover', [CoverController::class, 'store'])->name('articles.cover');
        Route::apiResource('categories', CategoryController::class)->except(['index', 'show']);
    });
});

// A partner sees its own things on its own domain. Its program reads another shape of answer.
Route::domain('{partner}.'.config()->string('helpdesk.partner_domain'))
    ->prefix('partners')
    ->name('partners.')
    ->middleware(RequirePartner::class)
    ->controller(PartnerController::class)
    ->group(function () {
        Route::get('hello', 'hello')->name('hello');
        Route::get('devices/{device}', 'device')->whereUuid('device')->name('devices.show');
        Route::middleware(Envelope::class)->group(function () {
            Route::get('credits/{credit}', 'credit')->whereNumber('credit')->name('credits.show');
            Route::delete('credits/{credit}', 'closeCredit')->whereNumber('credit')->name('credits.destroy');
            Route::get('rates/{currency}', 'rate')->name('rates.show');
        });
    });

// Whatever no other route takes.
Route::get('{fallback}', fn () => abort(404))->where('fallback', '.*')->fallback();
