<?php

declare(strict_types=1);

namespace Tests\Evidence;

use App\Models\User;
use Carbon\CarbonImmutable;
use Illuminate\Auth\Notifications\ResetPassword;
use Illuminate\Contracts\Encryption\Encrypter;
use Illuminate\Contracts\Foundation\Application;
use Illuminate\Foundation\Http\Middleware\PreventRequestForgery;
use Illuminate\Http\Middleware\TrustHosts;
use Illuminate\Http\Request;
use Illuminate\Http\UploadedFile;
use Illuminate\Notifications\Events\NotificationSent;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\Cookie;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\Session;
use Illuminate\Support\Str;
use Illuminate\Testing\TestResponse;
use InvalidArgumentException;
use Laravel\Sanctum\Sanctum;
use Laravel\Sanctum\TransientToken;
use stdClass;
use Symfony\Component\HttpFoundation\Response;
use Tests\TestCase;

/**
 * Sends the requests of one run, in order.
 */
final class Player
{
    private readonly World $world;

    /** The last request that changed something, and what was added since. */
    private string $since = '';

    /** @var list<string> */
    private array $added = [];

    /** @var array<string, string> The id here of what the reference made, by its id there. */
    private array $ids = [];

    private readonly Codes $codes;

    private readonly Sessions $sessions;

    /** What the last mail had in its link to choose another password. */
    private ?string $resetToken = null;

    public function __construct(private readonly TestCase $test, string $run)
    {
        $this->codes = new Codes;
        $this->sessions = new Sessions;
        $this->world = new World($test, $run, $this->codes);
        // Laravel lets every request of a test past this check, and these are about it too.
        app()->bind(PreventRequestForgery::class, fn (Application $app) => new class($app, $app->make(Encrypter::class)) extends PreventRequestForgery
        {
            protected function runningUnitTests(): bool
            {
                return false;
            }
        });
        Event::listen(function (NotificationSent $event): void {
            if ($event->notification instanceof ResetPassword) {
                $this->resetToken = $event->notification->token;
            }
        });
    }

    /**
     * Bring about what `Given` says, as far as that is not so already.
     */
    public function prepare(Entry $entry): void
    {
        $given = $entry->given;
        if (str_starts_with($given[0] ?? '', 'case: ') && $given[0] !== $this->since) {
            $this->since = $given[0];
            $this->added = [];
        }
        $before = $this->added;
        foreach ($given as $step) {
            $at = array_search($step, $before, true);
            if ($at !== false) {
                unset($before[$at]);
            } elseif (! str_starts_with($step, 'case: ')) {
                $this->added[] = $step;
                if (! $this->sendUnrecorded($step)) {
                    $this->world->add($step);
                }
            }
        }
        $this->world->setTime(self::value($given, 'time') ?? World::clock());
        $this->person($entry);
    }

    public function play(Entry $entry): stdClass
    {
        $this->prepare($entry);
        $entry = $this->codes->in($this->withResetToken($entry->withListsOfFiles()->withIds($this->ids)));
        $uri = self::signed(self::uri($entry));
        $address = self::value($entry->given, 'address');
        $this->stayAwake($entry);
        // `Given` does not name the requests before this one when they only read.
        if ($entry->case === 'too many requests' && $entry->method === 'GET') {
            for ($i = 0; $i < 100 && $this->send($entry, $uri, $address)->status() !== 429; $i++);
        }
        $response = $this->send($entry, $uri, $address);
        $this->pairIds($entry->answer, json_decode((string) $response->getContent()));
        $this->pairTags($entry->tag, $response->headers->get('ETag'));

        $route = request()->route();
        /** @var array<string, string> $parameters */
        $parameters = Arr::only($route?->originalParameters() ?? [], $route?->parameterNames() ?? []);
        // Like the host itself, what a route reads from it is not recorded.
        $parameters = array_filter($parameters, fn (string $name) => ! str_contains((string) $route?->getDomain(), "{{$name}}"), ARRAY_FILTER_USE_KEY);
        if ($route === null || $route->isFallback) {
            // No route takes this one, so its parameters are what the path of the entry has.
            $parameters = $entry->parameters;
        }

        return Recording::entry($entry, $parameters, $response);
    }

    /**
     * The address of a request. A path that no route takes is recorded as `fallback`,
     * which is what comes after /api/v2/, /api/ or /.
     */
    public static function uri(Entry $entry): string
    {
        $fallback = $entry->parameters['fallback'] ?? null;
        if ($fallback !== null) {
            $prefix = array_find(['/api/v2/', '/api/', '/'], fn (string $prefix) => str_starts_with($entry->path, $prefix));

            return $prefix.$fallback.self::query($entry->query);
        }
        $path = preg_replace_callback(
            '/(\/?)\{(\w+)[^}?]*(\??)\}/',
            function (array $match) use ($entry): string {
                [, $slash, $name, $optional] = $match;
                // A method that no route takes is recorded without its parameters, and any will do.
                $value = $entry->parameters[$name] ?? ($optional === '' ? '1' : null);

                return $value === null ? '' : $slash.str_replace('%2F', '/', rawurlencode($value));
            },
            $entry->path,
        );

        return $path.self::query($entry->query);
    }

    /**
     * Each application signs its links with a key of its own. So one that is recorded gets the signature from here.
     */
    private static function signed(string $uri): string
    {
        if (! str_contains($uri, 'signature=')) {
            return $uri;
        }
        // What somebody adds to a link is not signed.
        $signed = array_filter(explode('&', Str::after($uri, '?')), fn (string $pair) => Str::startsWith($pair, ['expires=', 'upload=']));
        // The link in a mail is signed without the host, because the mail has the one of APP_URL. So are those of a disk.
        $home = Str::startsWith($uri, ['/auth/', '/uploads/']) ? '' : 'http://example.com';
        $signature = hash_hmac('sha256', rtrim($home.Str::before($uri, '?').'?'.implode('&', $signed), '?'), config()->string('app.key'));

        // One that somebody changed has something behind it, and that stays.
        return (string) preg_replace('/signature=\w{64}/', "signature={$signature}", $uri);
    }

    /**
     * Send a request of `Given`, such as `10 times: POST /login {}, as guest, from 192.0.2.30`.
     */
    private function sendUnrecorded(string $step): bool
    {
        if (preg_match('/^(?:sent|(\d+) times): ([A-Z]+) (\S+) (.*), as (.+?)(?:, from ([\d.]+))?(?:, at (\S+))?$/s', $step, $match, PREG_UNMATCHED_AS_NULL) !== 1) {
            return false;
        }
        [, $times, $method, $path, $body, $as, $address, $time] = $match;
        $entry = new Entry('', (string) $method, (string) $path, '', (string) $as, [], [], [], [
            'Accept' => 'application/json',
            'Content-Type' => 'application/json',
        ], json_decode((string) $body));
        if ($time !== null) {
            $this->world->setTime($time);
        }
        for ($i = 0; $i < (int) ($times ?? 1); $i++) {
            $this->send($entry, $entry->path, $address);
        }

        return true;
    }

    /**
     * @return TestResponse<Response>
     */
    private function send(Entry $entry, string $uri, ?string $address): TestResponse
    {
        app()->forgetScopedInstances();
        auth()->forgetGuards();
        auth()->shouldUse('web');
        Session::flush();
        Cookie::flushQueuedCookies();
        $person = $this->person($entry);
        if ($person !== null && preg_match('#^/api/#', $entry->path) !== 1) {
            auth('web')->setUser($person);
        } elseif ($person !== null && World::scopes($entry->as) === ['*']) {
            // @phpstan-ignore argument.type (this is what Sanctum gives somebody with a session)
            auth('sanctum')->setUser($person->withAccessToken(new TransientToken));
            auth()->shouldUse('sanctum');
        } elseif ($person !== null) {
            Sanctum::actingAs($person, World::scopes($entry->as));
        }

        $type = $entry->headers['Content-Type'] ?? null;
        $fields = [];
        $files = [];
        $content = null;
        if ($type === 'multipart/form-data' && $entry->body instanceof stdClass) {
            /** @var stdClass&object{fields: stdClass|null, files: list<object{field: string, name: string, size: int}>} $form */
            $form = $entry->body;
            $fields = self::fields($form->fields);
            $files = self::files($form->files);
        } elseif (is_string($entry->body)) {
            $content = $entry->body;
        } elseif ($type === 'application/x-www-form-urlencoded' && $entry->body instanceof stdClass) {
            $fields = self::fields($entry->body);
        } elseif ($entry->body !== null) {
            $content = json_encode($entry->body, JSON_THROW_ON_ERROR | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
        }
        if ($type === 'application/x-www-form-urlencoded' && is_string($content)) {
            parse_str($content, $fields);
        }

        $server = ['REMOTE_ADDR' => $address ?? '192.0.2.1'];
        foreach ($entry->headers as $name => $value) {
            $key = strtoupper(str_replace('-', '_', $name));
            $server[$key === 'CONTENT_TYPE' ? $key : 'HTTP_'.$key] = $value;
        }
        if (isset($entry->headers['Authorization']) && ! str_starts_with($entry->headers['Authorization'], 'Basic ')) {
            $server['HTTP_AUTHORIZATION'] = 'Bearer '.$this->world->token($entry->as);
        }
        // A browser says where the page is from that sends a request.
        $server += isset($server['HTTP_ORIGIN']) ? [] : ['HTTP_SEC_FETCH_SITE' => 'same-origin'];
        $cookies = $this->cookiesOf($entry);
        if (isset($cookies['helpdesk_session'])) {
            $server += ['HTTP_REFERER' => 'http://example.com/'];
        }
        if (isset($entry->headers['Host'])) {
            // Laravel lets a test use any host, and example.com is not in the settings of the recording.
            app()->bind(TrustHosts::class, fn (Application $app) => new class($app) extends TrustHosts
            {
                protected function shouldSpecifyTrustedHosts(): bool
                {
                    return true;
                }
            });
        }
        $response = $this->test->call($entry->method, 'http://'.self::hostOf($entry).$uri, $fields, $cookies, $files, $server, $content);
        Request::setTrustedHosts([]);
        $this->keep($response);
        $this->sessions->keep($response->baseResponse, $cookies);

        return $response;
    }

    /**
     * The user to sign in, or null for a guest and for somebody who sends a token or a cookie.
     */
    private function person(Entry $entry): ?User
    {
        $sends = isset($entry->headers['Authorization']) || preg_match('/, by (token|session)/', $entry->as) === 1;

        return $sends ? null : $this->world->person($entry->as);
    }

    /**
     * A cookie that is encrypted is the one that the application gave before.
     *
     * @return array<string, string>
     */
    private function cookiesOf(Entry $entry): array
    {
        $cookies = [];
        $header = $entry->headers['Cookie'] ?? null;
        foreach ($header === null ? [] : explode('; ', $header) as $cookie) {
            [$name, $value] = explode('=', $cookie, 2);
            if ($value === '<encrypted>') {
                $cookies += $this->session($entry)['cookies'] ?? [];
            } else {
                $cookies[$name] = $value;
            }
        }
        if ($cookies === [] && str_contains($entry->as, ', by session')) {
            $cookies = $this->session($entry)['cookies'] ?? [];
        }

        return $cookies;
    }

    /**
     * @return array{user: int|string|null, waits: bool, cookies: array<string, string>, at: int}|null
     */
    private function session(Entry $entry): ?array
    {
        if (str_contains($entry->as, ', by session')) {
            return $this->sessions->of($this->world->person($entry->as)?->id);
        }

        return $this->sessions->of(null, waits: in_array('with the login that still waits for a code', $entry->given, true));
    }

    /**
     * A session ends after two hours without a request. In the runs that go on for longer, somebody looks at a page now
     * and then.
     */
    private function stayAwake(Entry $entry): void
    {
        $now = self::value($entry->given, 'time') ?? World::clock();
        $end = CarbonImmutable::parse($now)->getTimestamp();
        while (str_contains($entry->as, ', by session') && ($last = $this->session($entry)['at'] ?? $end) < $end - 3600) {
            $this->world->setTime(CarbonImmutable::createFromTimestamp($last + 3600)->toIso8601String());
            $this->send(new Entry('', 'GET', '/csrf-cookie', '', $entry->as, [], [], [], [], null), '/csrf-cookie', null);
        }
        $this->world->setTime($now);
    }

    /**
     * Each partner has a domain of its own. Which one a request is for, is not recorded: only the last ones of a run say it.
     */
    private static function hostOf(Entry $entry): string
    {
        if (isset($entry->headers['Host'])) {
            return $entry->headers['Host'];
        }
        if (! str_starts_with($entry->path, '/api/partners/') || $entry->case === 'on the main domain') {
            return 'example.com';
        }

        return ($entry->case === 'a partner we do not know' ? 'nobody' : 'riverside').'.partners.example.com';
    }

    /**
     * The link in the mail has a token of this application.
     */
    private function withResetToken(Entry $entry): Entry
    {
        $token = $entry->parameters['token'] ?? ($entry->body instanceof stdClass ? $entry->body->token ?? null : null);
        if ($this->resetToken === null || ! is_string($token) || $token === 'nothing' || ! str_starts_with($entry->path, '/passwords/reset')) {
            return $entry;
        }
        if (isset($entry->parameters['token'])) {
            return $entry->withParameters(['token' => $this->resetToken]);
        }
        $body = $entry->body instanceof stdClass ? clone $entry->body : new stdClass;
        $body->token = $this->resetToken;

        return $entry->withBody($body);
    }

    /**
     * Keep the tokens and codes that an answer gives, to send them later.
     *
     * @param  TestResponse<Response>  $response
     */
    private function keep(TestResponse $response): void
    {
        $body = json_decode((string) $response->getContent());
        $this->codes->keep($body);
        if ($response->isSuccessful() && $body instanceof stdClass && is_string($body->token ?? null)) {
            $user = ($body->user ?? null) instanceof stdClass ? $body->user->id ?? null : null;
            $this->world->remember($body->token, is_int($user) ? $user : null);
        }
    }

    /**
     * Half of a UUID is random. So a later request has to ask for the one that this application gave.
     */
    private function pairIds(mixed $there, mixed $here): void
    {
        if (is_string($there) && is_string($here) && Str::isUuid($there) && Str::isUuid($here)) {
            $this->ids[$there] = $here;
        } elseif ((is_array($there) || $there instanceof stdClass) && (is_array($here) || $here instanceof stdClass)) {
            $here = (array) $here;
            foreach ((array) $there as $key => $value) {
                $this->pairIds($value, $here[$key] ?? null);
            }
        }
    }

    /**
     * A tag is made of the bytes of an answer, which are others in each application.
     */
    private function pairTags(?string $there, ?string $here): void
    {
        if ($there !== null && $here !== null && strlen($there) === strlen($here)) {
            $this->ids[$there] = $here;
        }
    }

    /**
     * @param  list<string>  $given
     */
    private static function value(array $given, string $kind): ?string
    {
        $step = array_find($given, fn (string $step) => str_starts_with($step, $kind.': '));

        return $step === null ? null : substr($step, strlen($kind) + 2);
    }

    /**
     * @param  array<string, list<string>>  $query
     */
    private static function query(array $query): string
    {
        $pairs = [];
        foreach ($query as $name => $values) {
            foreach ($values as $value) {
                $pairs[] = rawurlencode($name).'='.rawurlencode($value);
            }
        }

        return $pairs === [] ? '' : '?'.implode('&', $pairs);
    }

    /**
     * Fields as PHP reads them: `answers[pace]` is a member, and `liked[]` a list.
     *
     * @return array<array-key, mixed>
     */
    private static function fields(?stdClass $fields): array
    {
        /** @var array<string, list<string>> $values */
        $values = (array) $fields;
        parse_str(ltrim(self::query($values), '?'), $read);

        return $read;
    }

    /**
     * @param  list<object{field: string, name: string, size: int}>  $files
     * @return array<string, UploadedFile|list<UploadedFile>>
     */
    private static function files(array $files): array
    {
        $uploads = $lists = [];
        foreach ($files as $file) {
            $upload = upload($file->name, self::content($file->name, $file->size));
            if (str_ends_with($file->field, '[]')) {
                $lists[substr($file->field, 0, -2)][] = $upload;
            } else {
                $uploads[$file->field] = $upload;
            }
        }

        return $uploads + $lists;
    }

    /**
     * Only the name and the size of a file are recorded. So this makes one of that
     * kind and size, or for a size that no picture can have, text.
     */
    public static function content(string $name, int $size): string
    {
        $chunk = fn (string $type, string $data) => pack('N', strlen($data)).$type.$data.pack('N', crc32($type.$data));
        $start = match (pathinfo($name, PATHINFO_EXTENSION)) {
            'png' => "\x89PNG\r\n\x1a\n"
                .$chunk('IHDR', pack('NNCCCCC', 8, 8, 1, 0, 0, 0, 0))
                .$chunk('IDAT', (string) gzcompress(str_repeat("\0\0", 8), 9))
                .$chunk('IEND', ''),
            'gif' => 'GIF89a',
            // The reference sends one that is not a PDF.
            'pdf' => $name === 'huge.pdf' ? '' : "%PDF-1.4\n",
            'txt' => "It broke.\n",
            'exe' => 'MZ',
            default => throw new InvalidArgumentException("Nobody has said what is in {$name}."),
        };

        return $size < strlen($start) ? str_repeat('x', $size) : str_pad($start, $size, "\n");
    }
}
