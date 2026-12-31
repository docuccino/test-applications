<?php

declare(strict_types=1);

use App\Enums\Feature;
use App\Enums\Scope;
use App\Http\Controllers\AttendanceController;
use App\Http\Controllers\BookingController;
use App\Http\Controllers\CourseController;
use App\Http\Controllers\DeviceCardController;
use App\Http\Controllers\DeviceController;
use App\Http\Controllers\DevicePhotoController;
use App\Http\Controllers\DeviceTokenController;
use App\Http\Controllers\ExportDevices;
use App\Http\Controllers\FeedbackController;
use App\Http\Controllers\FloorPlanController;
use App\Http\Controllers\HoldSlot;
use App\Http\Controllers\InspectionController;
use App\Http\Controllers\LanguageController;
use App\Http\Controllers\LiveController;
use App\Http\Controllers\LoanController;
use App\Http\Controllers\LookUpDevices;
use App\Http\Controllers\PreferencesController;
use App\Http\Controllers\RegistrationController;
use App\Http\Controllers\ShowCalendar;
use App\Http\Controllers\ShowCarrier;
use App\Http\Controllers\ShowHours;
use App\Http\Controllers\StoreroomController;
use App\Http\Controllers\TopicController;
use App\Http\Middleware\AcceptOnly;
use App\Http\Middleware\Deprecated;
use App\Http\Middleware\LimitBody;
use App\Http\Middleware\Localize;
use App\Http\Middleware\PinRevision;
use App\Http\Middleware\RequireActive;
use App\Http\Middleware\RequireConfirmedPassword;
use App\Http\Middleware\RequireScope;
use App\Http\Middleware\RequireStaff;
use App\Http\Middleware\RequireTechnician;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Request;
use Illuminate\Routing\Middleware\ValidateSignature;
use Illuminate\Support\Facades\Route;
use Laravel\Pennant\Middleware\EnsureFeaturesAreActive;

/*
 * The part of the API with versions, for customers and for the people who look after the devices.
 */

$staff = ['auth:sanctum', RequireActive::class, RequireStaff::class, RequireScope::any(...Scope::toRead('devices'))];
$technicians = ['auth:sanctum', RequireActive::class, RequireTechnician::class, RequireScope::any(Scope::DevicesWrite)];

Route::prefix('v1')->name('v1.')->middleware(Deprecated::class)->group(function () use ($staff) {
    Route::middleware($staff)->group(function () {
        Route::get('devices', [DeviceCardController::class, 'index'])->name('devices.index');
        Route::get('devices/{serial}', [DeviceCardController::class, 'show'])->name('devices.show');
    });
    Route::permanentRedirect('routers', '/api/v2/devices?kind=router')->name('routers');
    Route::redirect('courses/{year}', '/api/v2/calendar/{year}')->name('courses');
});

Route::prefix('v2')->name('v2.')->middleware([Localize::class, PinRevision::class])->group(function () use ($staff, $technicians) {
    Route::options('devices', fn () => response()->noContent()->withHeaders([
        'Allow' => 'GET, HEAD, OPTIONS, POST',
        'Accept-Post' => 'application/json',
    ]))->name('devices.options');

    Route::middleware($staff)->group(function () {
        Route::get('devices', [DeviceController::class, 'index'])->name('devices.index');
        Route::post('devices/lookup', LookUpDevices::class)->name('devices.lookup');
        Route::get('devices/export', ExportDevices::class)->middleware(AcceptOnly::types('application/json', 'text/csv'))->name('devices.export');
        Route::get('devices/{device}', [DeviceController::class, 'show'])->whereUuid('device')->name('devices.show');
        Route::get('devices/{device}/photo', [DevicePhotoController::class, 'show'])->name('devices.photo');
        Route::get('devices/{device}/photo/original', [DevicePhotoController::class, 'download'])->name('devices.photo.original');
        Route::get('storerooms', [StoreroomController::class, 'index'])->name('storerooms.index');
        Route::get('storerooms/{storeroom}', [StoreroomController::class, 'show'])->whereUlid('storeroom')->name('storerooms.show');
        Route::get('topics/{topic}', [TopicController::class, 'show'])->name('topics.show');
    });
    Route::get('floors/{floor}', [FloorPlanController::class, 'show'])->whereNumber('floor')->name('floors.show');
    Route::middleware($technicians)->group(function () {
        Route::apiResource('devices', DeviceController::class)->except(['index', 'show']);
        Route::post('devices/{device}/inspections', [InspectionController::class, 'store'])->middleware(LimitBody::to(kilobytes: 4))->name('devices.inspections.store');
        Route::post('devices/{device}/photo', [DevicePhotoController::class, 'store'])->middleware(LimitBody::to(kilobytes: 256, files: 4))->name('devices.photo.store');
        Route::put('storerooms/{storeroom}/sensor', [StoreroomController::class, 'replaceSensor'])->name('storerooms.sensor');
        Route::patch('storerooms/{storeroom}/settings', [StoreroomController::class, 'configure'])->name('storerooms.settings');
        Route::post('courses/{course:slug}/renumber', [CourseController::class, 'renumber'])->name('courses.renumber');
    });

    $lending = ['auth:sanctum', RequireActive::class, RequireScope::any(Scope::Loans), EnsureFeaturesAreActive::using(Feature::LoanDesk)];
    Route::apiResource('loans', LoanController::class)->only(['store', 'show'])->middleware($lending);

    Route::get('courses', [CourseController::class, 'index'])->name('courses.index');
    Route::get('courses/{course:slug}', [CourseController::class, 'show'])->name('courses.show');
    Route::get('courses/{course:slug}/flyer', [CourseController::class, 'flyer'])->withoutMiddleware(Localize::class)->name('courses.flyer');
    Route::get('calendar/{year?}/{month?}', ShowCalendar::class)->where('year', '20[0-9]{2}')->whereNumber('month')->name('calendar');
    Route::get('hours', ShowHours::class)->middleware('cache.headers:private;no_cache;must_revalidate')->name('hours');
    Route::get('languages', [LanguageController::class, 'index'])->name('languages.index');
    Route::get('languages/feed', [LanguageController::class, 'feed'])->name('languages.feed');
    Route::get('carrier', ShowCarrier::class)->middleware('throttle:carrier')->name('carrier');
    Route::apiSingleton('preferences', PreferencesController::class)->destroyable();
    Route::post('feedback', [FeedbackController::class, 'store'])->middleware('throttle:feedback')->name('feedback.store');

    Route::post('registrations', [RegistrationController::class, 'store'])->middleware('throttle:registrations')->name('registrations.store');
    Route::post('tokens', [DeviceTokenController::class, 'store'])->middleware('throttle:device-tokens')->name('tokens.store');
    Route::controller(DeviceTokenController::class)->prefix('tokens/current')->middleware(['auth:sanctum', RequireActive::class])->name('tokens.current.')->group(function () {
        Route::get('/', 'show')->name('show');
        Route::delete('/', 'destroy')->name('destroy');
    });
    Route::middleware(['auth:sanctum', RequireActive::class, RequireScope::any(Scope::Account)])->group(function () {
        Route::get('community', fn () => ['announcements', 'ideas'])->middleware(['verified', 'can:enter-community'])->name('community');
        // The support card.
        Route::get('card', fn (#[CurrentUser] User $user) => ['holder' => $user->name, 'number' => "C-{$user->id}"])
            ->middleware(RequireConfirmedPassword::class)
            ->name('card');
    });

    $customers = ['auth:sanctum', RequireActive::class, RequireScope::any(Scope::Bookings)];
    Route::post('bookings', [BookingController::class, 'store'])->middleware('throttle:bookings')->name('bookings.store');
    // Mail programs add where a click came from, and that must not break the link.
    Route::get('bookings/{booking}', [BookingController::class, 'show'])->middleware(ValidateSignature::absolute(['utm_source']))->name('bookings.show');
    Route::get('bookings/{booking}/pass', [BookingController::class, 'pass'])->middleware(ValidateSignature::absolute())->name('bookings.pass');
    Route::post('bookings/{booking}/links', [BookingController::class, 'links'])->middleware($customers)->name('bookings.links');
    Route::post('slots/{slot}/hold', HoldSlot::class)->middleware([...$customers, 'throttle:holds'])->name('slots.hold');

    Route::middleware(AcceptOnly::types('text/event-stream'))->group(function () use ($staff) {
        Route::get('live/slots', [LiveController::class, 'slots'])->name('live.slots');
        Route::get('live/announcements', [LiveController::class, 'announcements'])->name('live.announcements');
        Route::get('live/storerooms/{storeroom}/climate', [LiveController::class, 'climate'])->middleware($staff)->name('live.climate');
    });

    Route::middleware([...$customers, 'cache.headers:no_store'])->prefix('attendance')->name('attendance.')->group(function () {
        Route::get('/', [AttendanceController::class, 'index'])->name('index');
        Route::get('forecast', [AttendanceController::class, 'forecast'])->middleware(RequireTechnician::class)->name('forecast');
    });

    // Whatever no other route takes.
    Route::get('{fallback}', fn (Request $request) => response()->json([
        'message' => __('There is nothing at :path', ['path' => '/'.$request->path()]),
        'docs' => url('docs/v2'),
    ], 404))->where('fallback', '.*')->name('fallback')->fallback();
});
