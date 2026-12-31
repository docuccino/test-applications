<?php

declare(strict_types=1);

namespace App\Providers;

use App\Auth\Network;
use App\Auth\PretendGoogle;
use App\Auth\ScreenKey;
use App\Billing\Gateway;
use App\Billing\Sandbox;
use App\Enums\Feature;
use App\Enums\Role;
use App\Http\Middleware\CheckFileKind;
use App\Http\Middleware\LimitLength;
use App\Models\Article;
use App\Models\Comment;
use App\Models\Course;
use App\Models\Device;
use App\Models\Ticket;
use App\Models\User;
use App\Models\WorkOrder;
use App\Support\LenientQuery;
use App\Support\NumberSafeValidator;
use Carbon\CarbonImmutable;
use Carbon\CarbonInterface;
use Illuminate\Auth\Access\Response;
use Illuminate\Auth\Notifications\ResetPassword;
use Illuminate\Auth\Notifications\VerifyEmail;
use Illuminate\Cache\RateLimiting\Limit;
use Illuminate\Contracts\Translation\Translator;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\Relation;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Pagination\Paginator;
use Illuminate\Routing\ResponseFactory;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Facades\RateLimiter;
use Illuminate\Support\Facades\Route;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\Facades\Validator as ValidatorFacade;
use Illuminate\Support\ServiceProvider;
use Illuminate\Support\Str;
use Laravel\Pennant\Feature as Pennant;
use Laravel\Pennant\Middleware\EnsureFeaturesAreActive;
use Laravel\Socialite\Facades\Socialite;
use Symfony\Component\HttpFoundation\Response as Answer;

class AppServiceProvider extends ServiceProvider
{
    /** Far after the end of every list. */
    private const int LAST_PAGE = 1_000_000;

    /** @var array<class-string, class-string> */
    public array $bindings = [
        Gateway::class => Sandbox::class,
    ];

    public function boot(): void
    {
        JsonResource::withoutWrapping();
        Model::shouldBeStrict(! $this->app->isProduction());

        // The name of a class must not get into the database, or into an answer.
        Relation::enforceMorphMap([
            'article' => Article::class,
            'comment' => Comment::class,
            'course' => Course::class,
            'device' => Device::class,
            'ticket' => Ticket::class,
            'user' => User::class,
        ]);

        // All of Laravel, and laravel-data, write a time the same way.
        Carbon::serializeUsing(fn (CarbonInterface $time) => $time->format(config()->string('data.date_format')));
        CarbonImmutable::serializeUsing(fn (CarbonInterface $time) => $time->format(config()->string('data.date_format')));

        ValidatorFacade::resolver(fn (Translator $translator, array $data, array $rules, array $messages, array $attributes) => new NumberSafeValidator($translator, $data, $rules, $messages, $attributes));

        $this->limits();
        $this->features();
        $this->linksInMails();
        $this->screens();
        $this->workOrderCodes();
        if ($this->app->isLocal() && blank(config('services.google.client_id'))) {
            Socialite::extend('google', fn () => Socialite::buildProvider(PretendGoogle::class, config()->array('services.google')));
        }

        // Laravel makes this route by itself, and takes a file of any size and kind there.
        $this->app->booted(function (): void {
            Route::getRoutes()->refreshNameLookups();
            Route::getRoutes()->getByName('storage.incoming.upload')?->middleware([LimitLength::to(megabytes: 512), CheckFileKind::class]);
            Route::getRoutes()->getByName('storage.incoming')?->middleware(CheckFileKind::class);
        });

        // Whoever joined this very moment waits a little.
        Gate::define('enter-community', fn (User $user) => $user->created_at->isBefore(now()) ? Response::allow() : Response::denyAsNotFound());

        // The first item of the largest page that PHP can count is one that it cannot, which would be a 500.
        Paginator::currentPageResolver(fn (string $name = 'page') => min((new LenientQuery(request()))->number($name, 1, min: 1), self::LAST_PAGE));
    }

    private function features(): void
    {
        Pennant::define(Feature::LoanDesk, fn (User $user) => $user->role === Role::Technician);
        Pennant::define(Feature::PassLayout, fn () => config('helpdesk.pass_layout'));
        Pennant::define(Feature::VoiceGuides, fn () => config()->boolean('helpdesk.voice_guides'));
        // For any other flag, the 400 that Laravel gives by itself.
        EnsureFeaturesAreActive::whenInactive(fn (Request $request, array $features) => in_array(Feature::LoanDesk->value, $features, true)
            ? response()->json(['message' => 'The loan desk is not open to you.'], 403)
            : abort(400, 'This is switched off.'));
    }

    /**
     * The code of a repair is on a sticker, in groups of four, and people type it as they like.
     */
    private function workOrderCodes(): void
    {
        Route::pattern('tracked', '[A-Za-z0-9-]{12,14}');
        Route::bind('tracked', fn (string $code) => WorkOrder::query()->where('code', Str::upper(Str::remove('-', $code)))->firstOrFail());
        ResponseFactory::macro('unstored', fn (mixed $data, int $status = 200): JsonResponse => new JsonResponse($data, $status, ['Cache-Control' => 'no-store']));
    }

    private function screens(): void
    {
        Auth::viaRequest('screen', ScreenKey::inHeader(...));
        Auth::viaRequest('old-screen', ScreenKey::inQuery(...));
    }

    /**
     * A link in a mail begins with APP_URL. Otherwise it would begin with the host that the request names. Whoever asks for
     * a link for somebody else could name their own, and get the token when that person clicks.
     */
    private function linksInMails(): void
    {
        $home = fn (string $path) => rtrim(config()->string('app.url'), '/').$path;
        ResetPassword::createUrlUsing(fn (mixed $user, #[\SensitiveParameter] string $token) => $home(
            route('password.reset', ['token' => $token, 'email' => data_get($user, 'email')], absolute: false),
        ));
        VerifyEmail::createUrlUsing(fn (User $user) => $home(
            URL::temporarySignedRoute('verification.verify', now()->addHour(), ['id' => $user->id, 'hash' => sha1($user->email)], absolute: false),
        ));
    }

    /**
     * Every route that says whether a password is right has a limit, and every one that guests can write to.
     */
    private function limits(): void
    {
        $who = fn (Request $request) => (string) ($request->user()->id ?? Network::of($request));
        $whoMaybe = fn (Request $request) => auth('sanctum')->id() ?? Network::of($request);
        $perNetwork = fn (int $requests) => fn (Request $request) => Limit::perMinute($requests)->by(Network::of($request));

        RateLimiter::for('sign-in', $perNetwork(10));
        RateLimiter::for('social-sign-in', $perNetwork(20));
        RateLimiter::for('device-tokens', $perNetwork(20));
        RateLimiter::for('registrations', $perNetwork(10));
        RateLimiter::for('registration-forms', $perNetwork(30));
        RateLimiter::for('password-links', $perNetwork(5));
        RateLimiter::for('passwords', $perNetwork(10));
        RateLimiter::for('contact', $perNetwork(10));
        // Ten mails a day are enough to find one of them.
        RateLimiter::for('verification-mails', fn (Request $request) => [
            Limit::perMinute(3)->by($who($request)),
            Limit::perDay(10)->by('day:'.$who($request)),
        ]);
        RateLimiter::for('verification-links', fn (Request $request) => Limit::perMinute(6)->by($who($request)));
        RateLimiter::for('deliveries', fn (Request $request) => Limit::perMinute(10)->by($who($request)));
        RateLimiter::for('bookings', fn (Request $request) => Limit::perMinute(8)->by($whoMaybe($request)));
        RateLimiter::for('feedback', fn (Request $request) => Limit::perMinute(10)->by($whoMaybe($request)));
        RateLimiter::for('carrier', fn (Request $request) => Limit::perMinute(30)->by($whoMaybe($request)));
        // Deliberate: without by() a limit counts everybody together. So the third customer in a minute is refused, however
        // little each of them asks. A real application limits each customer too.
        RateLimiter::for('holds', fn () => Limit::perMinute(2));
        // Only a code that is wrong counts. Whoever has a right one may look as often as they like.
        RateLimiter::for('work-order-codes', fn (Request $request) => Limit::perMinute(10)->by(Network::of($request))
            ->after(fn (Answer $answer) => $answer->getStatusCode() === 404));
        RateLimiter::for('votes', $perNetwork(20));
        RateLimiter::for('password-guesses', fn (Request $request) => Limit::perMinute(10)->by($who($request)));
    }
}
