<?php

declare(strict_types=1);

namespace Tests\Evidence;

use App\Models\Slot;
use App\Models\User;
use App\Support\SlotHolds;
use Carbon\CarbonImmutable;
use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\Factory;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Schema;
use Illuminate\Support\Facades\Storage;
use Illuminate\Support\Str;
use InvalidArgumentException;
use Laravel\Pennant\Feature;
use Laravel\Socialite\Facades\Socialite;
use Laravel\Socialite\Two\User as Profile;
use ParagonIE\ConstantTime\Base32;
use PragmaRX\Google2FA\Google2FA;
use Ramsey\Uuid\Uuid;
use Ramsey\Uuid\UuidInterface;
use stdClass;
use Symfony\Component\Uid\Ulid;
use Tests\TestCase;

/**
 * What stands before the first request, and what `Given` adds to it: see
 * "Send the same requests" in the README at the root.
 */
final class World
{
    /** Words that need code of a run that is not written yet, such as the lock that somebody holds. */
    public const array UNWRITTEN = [];

    private const string TIME = '/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/';

    private static ?string $password = null;

    /** @var object{clock: string, password: string, settings: object{CARRIER_URL: string}, data: stdClass}|null */
    private static ?object $file = null;

    /** @var array<string, int> The id of each person, by who they are, such as "agent 2". */
    private array $people = [];

    /** @var list<array{user: int|null, token: string}> The tokens that somebody got, the newest last. */
    private array $tokens = [];

    /** @var array{string, int}|null What the carrier answers, or null when it cannot be reached. */
    private ?array $carrier = null;

    /** What the application that gets our webhooks answers, or null when it cannot be reached. */
    private ?int $receiver = null;

    public function __construct(private readonly TestCase $test, string $run, private readonly Codes $codes)
    {
        $settings = (array) self::file()->settings;
        foreach (Reference::runs()[$run] as $entry) {
            foreach ($entry->given as $given) {
                if (preg_match('/^setting: (\w+)=(.*)$/', $given, $match) === 1) {
                    $settings[$match[1]] = $match[2];
                }
            }
        }
        /** @var array<string, string> $settings */
        $test->startWith($settings);
        $this->setTime(self::file()->clock);
        $this->fixRandomness($run);
        Http::preventStrayRequests();
        Http::fake([
            self::file()->settings->CARRIER_URL.'/*' => fn () => $this->carrier === null
                ? throw new ConnectionException('Connection refused')
                : Factory::response($this->carrier[0], $this->carrier[1], $this->carrier[1] === 503 ? [] : ['Content-Type' => 'application/json']),
            'hooks.example.com/*' => fn () => $this->receiver === null
                ? throw new ConnectionException('Connection refused')
                : Factory::response('', $this->receiver),
        ]);
        Storage::fake('local');
        Storage::fake('public', ['url' => config('filesystems.disks.public.url')]);
        // The links of a fake disk have no signature, so this one is only empty.
        config()->set('filesystems.disks.incoming.root', storage_path('framework/testing/disks/incoming'));
        Storage::forgetDisk('incoming');
        array_map(Storage::disk('incoming')->deleteDirectory(...), Storage::disk('incoming')->directories());
    }

    public static function clock(): string
    {
        return self::file()->clock;
    }

    /**
     * Files get the time of the clock too, because an answer can say when one changed. So do those that ship with the
     * application.
     */
    public function setTime(string $time): void
    {
        $time = Carbon::parse($time);
        $this->test->travelTo($time);
        foreach (array_map(Storage::disk(...), ['local', 'public', 'incoming']) as $disk) {
            foreach ($disk->allFiles() as $file) {
                touch($disk->path($file), $time->getTimestamp());
            }
        }
        foreach (glob(resource_path('floors/*')) ?: [] as $file) {
            touch($file, $time->getTimestamp());
        }
    }

    /**
     * Do one step of `Given` that is no request.
     */
    public function add(string $given): void
    {
        [$kind, $rest] = array_pad(explode(': ', $given, 2), 2, '');
        match ($kind) {
            'data' => $this->put($rest),
            'file' => $this->putFile($rest),
            'time', 'address', 'setting', 'case' => null,
            default => $this->tell($given),
        };
    }

    /**
     * The user that `As` names, or null for a guest.
     */
    public function person(string $as): ?User
    {
        $who = Str::before($as, ',');
        if ($who === 'guest') {
            return null;
        }

        return User::query()->findOrFail($this->people[$who] ?? throw new InvalidArgumentException("Nobody is \"{$who}\" in this run."));
    }

    /**
     * The scopes that `As` names, or all of them.
     *
     * @return list<string>
     */
    public static function scopes(string $as): array
    {
        return match (true) {
            str_contains($as, ', without scopes') => [],
            preg_match('/, only for ([\w:]+)/', $as, $match) === 1 => [$match[1]],
            default => ['*'],
        };
    }

    public function remember(string $token, ?int $user): void
    {
        $this->tokens[] = ['user' => $user, 'token' => $token];
    }

    /**
     * The newest token of a person, or a token that nobody ever got.
     */
    public function token(string $as): string
    {
        if (! str_contains($as, ', by token')) {
            return '99|helpdesk_unknown';
        }
        $user = $this->people[Str::before($as, ',')] ?? null;
        $own = array_filter($this->tokens, fn (array $token) => $token['user'] === $user);

        return (array_last($own) ?? array_last($this->tokens) ?? throw new InvalidArgumentException("\"{$as}\" has no token yet."))['token'];
    }

    /**
     * Words for what is outside the application. A run that needs others adds them here.
     */
    private function tell(string $given): void
    {
        if ($given === 'the application is down for maintenance') {
            // Its own driver writes a file, and that would take the other tests down too.
            config()->set(['app.maintenance.driver' => 'cache', 'app.maintenance.store' => 'array']);
            app()->maintenanceMode()->activate(['retry' => 300, 'status' => 503]);
        } elseif ($given === 'with the login that still waits for a code') {
            // The browser sends it: see Browsers.
        } elseif (preg_match('/^Google says: (.+)$/', $given, $match) === 1) {
            config()->set('services.google.client_id', 'helpdesk');
            /** @var array<string, mixed> $profile */
            $profile = json_decode($match[1], true, flags: JSON_THROW_ON_ERROR);
            Socialite::fake('google', (new Profile)->setRaw($profile)->map(['id' => $profile['sub'], 'name' => $profile['name'], 'email' => $profile['email']]));
        } elseif ($given === 'the carrier cannot be reached') {
            $this->carrier = null;
        } elseif (preg_match('/^the carrier answers: (\d+)(?: (.+))?$/', $given, $match) === 1) {
            $this->carrier = [$match[2] ?? '', (int) $match[1]];
        } elseif ($given === 'the other application cannot be reached') {
            $this->receiver = null;
        } elseif (preg_match('/^the other application answers: (\d+)$/', $given, $match) === 1) {
            $this->receiver = (int) $match[1];
        } elseif ($given === 'another process renumbers this course') {
            Cache::lock('renumber:first-router', 3600)->get();
        } elseif ($given === 'a customer holds slot 1 for two hours') {
            $until = CarbonImmutable::parse(self::clock())->addHours(2);
            SlotHolds::place((new Slot)->forceFill(['id' => 1]), (new User)->forceFill(['id' => $this->people['customer']]), $until);
        } elseif ($given === 'the passes are made in the compact layout') {
            config()->set('helpdesk.pass_layout', 'compact');
            Feature::flushCache();
        } else {
            throw new InvalidArgumentException("Nobody has written what \"{$given}\" means here. Add it to ".self::class.'::tell(), and take it out of UNWRITTEN.');
        }
    }

    /**
     * Put rows of helpdesk.json in the database. One that is there already changes.
     */
    private function put(string $name): void
    {
        $tables = self::file()->data->{$name} ?? throw new InvalidArgumentException("helpdesk.json has no data \"{$name}\".");
        Schema::withoutForeignKeyConstraints(function () use ($tables): void {
            /** @var array<string, list<array<string, mixed>>> $tables */
            $tables = (array) $tables;
            foreach ($tables as $table => $rows) {
                foreach ($rows as $row) {
                    $this->putRow($table, (array) $row);
                }
            }
        });
    }

    /**
     * @param  array<string, mixed>  $row
     */
    private function putRow(string $table, array $row): void
    {
        if ($table === 'users') {
            $id = $row['id'];
            $as = $row['as'];
            if (is_int($id) && is_string($as)) {
                $this->people[$as] = $id;
            }
            unset($row['as']);
            $row['password'] = self::password();
            // The reference finds the account of the screens by its address.
            $row['is_screen'] = $row['email'] === 'desk@example.com';
            if (isset($row['two_factor']) && is_string($row['email'])) {
                $row['two_factor'] = $this->codes->turnedOn($row['email']);
            }
        }
        if ($table === 'personal_access_tokens') {
            $row = $this->forSanctum($row);
        }
        $columns = Schema::getColumnListing($table);
        foreach (array_intersect(['created_at', 'updated_at'], $columns) as $column) {
            $row[$column] ??= self::clock();
        }
        foreach ($row as $column => $value) {
            if (is_string($value) && Schema::getColumnType($table, $column) === 'blob') {
                $row[$column] = base64_decode($value, true);

                continue;
            }
            if (is_array($value) || is_object($value)) {
                $row[$column] = json_encode($value, JSON_THROW_ON_ERROR);
            } elseif (is_string($value) && preg_match(self::TIME, $value) === 1) {
                $time = Carbon::parse($value);
                $row[$column] = Schema::getColumnType($table, $column) === 'date' ? $time->toDateString() : $time->toDateTimeString();
            }
        }

        if (isset($row['id'])) {
            DB::table($table)->updateOrInsert(['id' => $row['id']], $row);
        } else {
            DB::table($table)->insertOrIgnore($row);
        }
    }

    /**
     * Sanctum has its own names, and only the hash of a token. So this makes one to send.
     *
     * @param  array<string, mixed>  $row
     * @return array<string, mixed>
     */
    private function forSanctum(array $row): array
    {
        $secret = config()->string('sanctum.token_prefix').Str::random(48);
        if (is_int($row['id']) && is_int($row['user_id'])) {
            $this->remember("{$row['id']}|{$secret}", $row['user_id']);
        }
        $row += ['tokenable_type' => (new User)->getMorphClass(), 'tokenable_id' => $row['user_id'], 'abilities' => $row['scopes']];
        $row['token'] = hash('sha256', $secret);
        unset($row['user_id'], $row['scopes']);

        return $row;
    }

    /**
     * Nothing says on which disk a file is. The words are the ones that the reference uploads.
     */
    private function putFile(string $path): void
    {
        foreach ([Storage::disk('local'), Storage::disk('public')] as $disk) {
            if (! $disk->exists($path)) {
                $disk->put($path, match (true) {
                    str_ends_with($path, '.png') => Player::content($path, 97),
                    str_ends_with($path, '.mp3') => "ID3\x03\0\0\0\0\0\0pretend audio",
                    str_starts_with($path, 'transcripts/') => "Welcome.\nPress one.\n",
                    default => "It broke.\n",
                });
            }
        }
    }

    /**
     * Each run begins with the same ids and tokens, so a new request changes only its own run.
     */
    private function fixRandomness(string $run): void
    {
        $made = 0;
        Str::createRandomStringsUsing(function (int $length) use ($run, &$made): string {
            $made++;
            $text = '';
            for ($i = 0; strlen($text) < $length; $i++) {
                $text .= str_replace(['+', '/', '='], '', base64_encode(hash('sha256', "{$run} {$made} {$i}", true)));
            }

            return substr($text, 0, $length);
        });
        app()->bind(Google2FA::class, fn () => new class extends Google2FA
        {
            public function generateSecretKey($length = 32, $prefix = ''): string
            {
                return substr(Base32::encodeUpper(Str::random($length)), 0, $length);
            }
        });
        $start = Carbon::parse(self::clock())->getTimestampMs();
        $ids = 0;
        Str::createUuidsUsing(function () use ($start, &$ids): UuidInterface {
            $time = str_pad(dechex((int) $start), 12, '0', STR_PAD_LEFT);

            return Uuid::fromString(sprintf('%s-%s-7%03x-8000-%012x', substr($time, 0, 8), substr($time, 8), ++$ids, $ids));
        });
        Str::createUlidsUsing(function () use (&$ids): Ulid {
            return new Ulid(substr(Ulid::generate(Carbon::parse(self::clock())), 0, 10).sprintf('%016d', ++$ids));
        });
    }

    /**
     * Hashing takes time, and everybody has the same password.
     */
    private static function password(): string
    {
        return self::$password ??= Hash::make(self::file()->password);
    }

    /**
     * @return object{clock: string, password: string, settings: object{CARRIER_URL: string}, data: stdClass}
     */
    private static function file(): object
    {
        if (self::$file === null) {
            /** @var object{clock: string, password: string, settings: object{CARRIER_URL: string}, data: stdClass} $file */
            $file = Reference::read('helpdesk.json');
            self::$file = $file;
        }

        return self::$file;
    }
}
