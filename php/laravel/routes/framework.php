<?php

declare(strict_types=1);

use App\Enums\Feature;
use App\Enums\Scope;
use App\Http\Controllers\Framework\ArticleTextController;
use App\Http\Controllers\Framework\CalendarController;
use App\Http\Controllers\Framework\CourseKitController;
use App\Http\Controllers\Framework\DeviceNetworkController;
use App\Http\Controllers\Framework\InventoryController;
use App\Http\Controllers\Framework\MakerController;
use App\Http\Controllers\Framework\MakerSearchController;
use App\Http\Controllers\Framework\ScreenController;
use App\Http\Controllers\Framework\SparePartController;
use App\Http\Controllers\Framework\UploadController;
use App\Http\Controllers\Framework\VisitController;
use App\Http\Controllers\Framework\VoiceGuideController;
use App\Http\Controllers\Framework\WorkOrderController;
use App\Http\Controllers\RegistrationController;
use App\Http\Middleware\LimitBody;
use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireScope;
use App\Http\Middleware\RequireStaff;
use App\Http\Middleware\RequireTechnician;
use App\Http\Middleware\SignInWithBasic;
use Illuminate\Foundation\Http\Middleware\HandlePrecognitiveRequests;
use Illuminate\Support\Facades\Route;
use Laravel\Pennant\Middleware\EnsureFeaturesAreActive;

/*
 * What only Laravel for PHP does, or does in its own way. The applications in other frameworks need not have these.
 */

Route::prefix('framework')->name('framework.')->group(function () {
    Route::middleware(['auth:sanctum', RequireActive::class, RequireStaff::class, RequireScope::any(...Scope::toRead('devices'))])->group(function () {
        Route::controller(MakerController::class)->prefix('makers')->name('makers.')->whereNumber('maker')->group(function () {
            Route::get('/', 'index')->name('index');
            Route::get('lookup', 'lookUp')->name('lookup');
            Route::get('{maker}', 'show')->name('show');
            Route::get('{maker}/deployed', 'deployed')->middleware('cache.headers:private;max_age=600;etag')->name('deployed');
            Route::get('{maker}/devices/{device:serial_number}', 'device')->name('devices.show');
        });
        Route::controller(SparePartController::class)->prefix('parts')->name('parts.')->whereUuid('part')->group(function () {
            Route::get('/', 'index')->name('index');
            Route::get('{part}', 'show')->name('show');
            Route::get('{part}/drawing', 'drawing')->name('drawing');
        });
        Route::get('search/makers', MakerSearchController::class)->name('makers.search');
        Route::apiSingleton('devices.network', DeviceNetworkController::class)->only('show')->whereUuid('device');
        Route::apiResource('inventory/devices', InventoryController::class)->only(['index', 'show'])->whereUuid('device')->names('inventory.devices');
    });

    Route::middleware(['auth:sanctum', RequireActive::class, RequireTechnician::class, RequireScope::any(Scope::DevicesWrite)])->group(function () {
        Route::apiSingleton('devices.network', DeviceNetworkController::class)->creatable()->except('show')->whereUuid('device');
        Route::post('parts', [SparePartController::class, 'store'])->name('parts.store');
        Route::post('parts/{part}/deliveries', [SparePartController::class, 'deliver'])->whereUuid('part')->name('parts.deliver');
        Route::patch('makers/{maker}', [MakerController::class, 'update'])->whereNumber('maker')->name('makers.update');
        Route::put('courses/{course:slug}/devices', [CourseKitController::class, 'update'])->name('courses.devices');
        Route::post('courses/{course:slug}/topics/toggle', [CourseKitController::class, 'toggleTopics'])->name('courses.topics');
    });

    Route::middleware(['auth:sanctum', RequireActive::class, RequireStaff::class])->group(function () {
        // A visit that was cancelled is gone for good.
        $gone = fn () => response()->json(['message' => 'This visit was cancelled, or never planned.'], 410);

        Route::middleware(RequireScope::any(...Scope::toRead('customers')))->group(function () use ($gone) {
            Route::get('visits', [VisitController::class, 'index'])->name('visits.index');
            Route::get('visits/{visit}', [VisitController::class, 'show'])->whereUuid('visit')->missing($gone)->name('visits.show');
        });
        Route::middleware([RequireTechnician::class, RequireScope::any(Scope::CustomersWrite)])->group(function () use ($gone) {
            Route::post('customers/{customer}/visits', [VisitController::class, 'store'])->whereUuid('customer')->name('visits.store');
            Route::put('visits/{visit}/done', [VisitController::class, 'done'])->whereUuid('visit')->missing($gone)->name('visits.done');
            Route::put('visits/{visit}/missed', [VisitController::class, 'missed'])->whereUuid('visit')->missing($gone)->name('visits.missed');
            Route::delete('visits/{visit}', [VisitController::class, 'destroy'])->whereUuid('visit')->missing($gone)->name('visits.destroy');
        });
    });
    // The controller says itself who may use these.
    Route::controller(WorkOrderController::class)->prefix('work-orders')->name('work-orders.')->group(function () {
        Route::query('/', 'search')->name('search');
        Route::get('export', 'export')->name('export');
        Route::get('track/{tracked}', 'track')->name('track');
        Route::put('{order}/self-test', 'saveSelfTest')->whereUuid('order')->name('self-test');
    });
    Route::apiResource('devices.work-orders', WorkOrderController::class)->shallow()->parameters(['work-orders' => 'order'])->whereUuid(['device', 'order']);

    // A phone cannot get a token, but it can send a password.
    Route::get('calendar.ics', CalendarController::class)->middleware(SignInWithBasic::class)->name('calendar');

    Route::post('uploads', [UploadController::class, 'store'])->middleware(['auth:sanctum', RequireActive::class, RequireTechnician::class, RequireScope::any(Scope::DevicesWrite)])->name('uploads.store');

    Route::get('articles/{article}/text', ArticleTextController::class)->name('articles.text');

    Route::middleware(EnsureFeaturesAreActive::using(Feature::VoiceGuides))->controller(VoiceGuideController::class)->group(function () {
        Route::get('guides/{path}', 'show')->where('path', '[A-Za-z0-9_. /-]+')->name('guides.show');
        Route::get('transcripts/{language}', 'transcript')->whereAlpha('language')->name('transcripts.show');
    });

    Route::controller(ScreenController::class)->prefix('screens')->name('screens.')->group(function () {
        Route::get('me', 'show')->middleware('auth:screen,old-screen')->name('me');
        Route::get('greeting', 'greeting')->name('greeting');
        Route::any('mirror', 'mirror')->middleware(LimitBody::to(bytes: 64))->name('mirror');
        Route::middleware('auth:screen')->group(function () {
            Route::match(['put', 'post'], '{screen}/heartbeat', 'heartbeat')->whereAlphaNumeric('screen')->middleware(LimitBody::to(kilobytes: 4))->name('heartbeat');
            Route::post('checksum', 'checksum')->middleware(LimitBody::to(kilobytes: 1024))->name('checksum');
        });
    });

    // A form asks while somebody fills it in, so the limit is wider.
    Route::post('registrations', [RegistrationController::class, 'store'])
        ->middleware([HandlePrecognitiveRequests::class, 'throttle:registration-forms'])
        ->name('registrations.store');
});
