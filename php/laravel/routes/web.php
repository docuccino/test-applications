<?php

declare(strict_types=1);

use App\Http\Controllers\ConfirmPassword;
use App\Http\Controllers\EmailVerificationController;
use App\Http\Controllers\PageController;
use App\Http\Controllers\PasswordResetController;
use App\Http\Controllers\SessionController;
use App\Http\Controllers\SocialSessionController;
use App\Http\Controllers\TwoFactorChallengeController;
use App\Http\Controllers\TwoFactorController;
use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireConfirmedPassword;
use App\Http\Middleware\SignSuspendedOut;
use Illuminate\Support\Facades\Route;

/*
 * What needs a session: signing in with a cookie, and a few pages. What is under /auth and /passwords always answers with
 * JSON.
 */

Route::get('csrf-cookie', fn () => response()->noContent())->name('csrf-cookie');

Route::prefix('auth')->group(function () {
    Route::post('session', [SessionController::class, 'store'])->name('sessions.store');
    Route::delete('session', [SessionController::class, 'destroy'])->middleware('auth')->name('sessions.destroy');
    Route::middleware('throttle:social-sign-in')->controller(SocialSessionController::class)->name('social.')->group(function () {
        Route::get('{provider}/redirect', 'redirect')->name('redirect');
        Route::get('{provider}/callback', 'callback')->name('callback');
    });
    Route::get('two-factor-challenge', [TwoFactorChallengeController::class, 'show'])->name('two-factor.challenge');
    Route::post('two-factor-challenge', [TwoFactorChallengeController::class, 'store'])->name('two-factor.challenge.store');

    Route::middleware(['auth', RequireActive::class])->group(function () {
        Route::post('confirm-password', ConfirmPassword::class)->middleware('throttle:password-guesses')->name('password.confirm');

        Route::middleware(RequireConfirmedPassword::class)->prefix('two-factor')->name('two-factor.')->group(function () {
            Route::post('/', [TwoFactorController::class, 'store'])->name('store');
            Route::post('confirm', [TwoFactorController::class, 'confirm'])->name('confirm');
            Route::put('recovery-codes', [TwoFactorController::class, 'replaceRecoveryCodes'])->name('recovery-codes');
            Route::delete('/', [TwoFactorController::class, 'destroy'])->name('destroy');
        });

        // Laravel looks for these names when it sends somebody here, or writes the mail.
        Route::get('email/verify', [EmailVerificationController::class, 'show'])->name('verification.notice');
        Route::post('email/verification-notification', [EmailVerificationController::class, 'store'])->middleware('throttle:verification-mails')->name('verification.send');
        Route::get('email/verify/{id}/{hash}', [EmailVerificationController::class, 'update'])->middleware(['throttle:verification-links', 'signed:relative'])->name('verification.verify');
    });
});

Route::prefix('passwords')->name('password.')->group(function () {
    Route::post('links', [PasswordResetController::class, 'store'])->middleware('throttle:password-links')->name('email');
    Route::middleware('throttle:passwords')->group(function () {
        Route::get('reset/{token}', [PasswordResetController::class, 'show'])->name('reset');
        Route::post('reset', [PasswordResetController::class, 'update'])->name('update');
    });
});

Route::view('plans', 'pages.plans')->name('plans');
Route::permanentRedirect('pricing', '/plans')->name('pricing');
Route::get('help/{article}', [PageController::class, 'article'])->name('help.article');
Route::view('contact', 'pages.contact')->name('contact');
Route::post('contact', [PageController::class, 'contact'])->middleware('throttle:contact')->name('contact.store');

Route::middleware([SignSuspendedOut::class, 'guest'])->group(function () {
    Route::view('login', 'pages.login')->name('login');
    Route::post('login', [SessionController::class, 'storeInBrowser'])->middleware('throttle:password-guesses')->name('login.store');
});
// Laravel sends people who are signed in already to the route with this name.
Route::get('account', [PageController::class, 'account'])->middleware(['auth', RequireActive::class])->name('home');

Route::get('{fallback}', fn () => abort(404))->where('fallback', '.*')->name('fallback')->fallback();
