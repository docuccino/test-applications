<?php

declare(strict_types=1);

namespace Tests\Evidence;

/**
 * The requests to routes that go/laravel does not have. They need the data of helpdesk.json too.
 */
final class OwnRuns
{
    /** @var list<Entry> */
    private array $entries = [];

    /**
     * @param  list<string>  $given
     */
    private function __construct(private readonly string $run, private array $given) {}

    /**
     * @return array<string, list<Entry>>
     */
    public static function all(): array
    {
        $runs = [
            self::makers(new self('makers of Laravel for PHP', ['data: makers', 'data: makers 2'])),
            self::inventory(new self('inventory', ['data: makers', 'data: makers 2'])),
            (new self('hosts', []))->get('/up', 'on a host that is not ours', 'guest', headers: ['Host' => 'www.example.org']),
            self::uploads(new self('uploads of Laravel for PHP', ['data: uploads', 'data: uploads 2'])),
            self::guides(new self('voice guides of Laravel for PHP', ['file: guides/en/line 1/intro.mp3', 'file: transcripts/en.txt'])),
            self::guidesSwitchedOff(new self('voice guides switched off', ['setting: VOICE_GUIDES=false', 'file: guides/en/line 1/intro.mp3'])),
        ];

        return array_column(array_map(fn (self $run) => [$run->run, $run->entries], $runs), 1, 0);
    }

    private static function makers(self $run): self
    {
        $first = ['maker' => '1', 'device' => '2024.S1'];
        $printers = ['maker' => '2'];
        $name = ['name' => 'Harbour Printers'];

        return $run
            ->refused('GET /api/framework/makers/{maker}/devices/{device:serial_number}', 'technician', $first)
            ->get('/api/framework/makers/{maker}/devices/{device:serial_number}', 'found', 'technician', $first)
            ->get('/api/framework/makers/{maker}/devices/{device:serial_number}', 'of another maker', 'technician', ['maker' => '2', 'device' => '2024.S1'])
            ->get('/api/framework/makers/{maker}/devices/{device:serial_number}', 'missing', 'technician', ['maker' => '1', 'device' => '9999.X9'])
            ->refused('PATCH /api/framework/makers/{maker}', 'technician', $printers, $name)
            ->send('PATCH /api/framework/makers/{maker}', 'wrong', 'technician', $printers, ['name' => '', 'country' => 'Holland', 'website' => 'http://harbour.example.com', 'closed_on' => '2003-01-10'])
            ->send('PATCH /api/framework/makers/{maker}', 'nothing', 'technician', $printers, [])
            ->send('PATCH /api/framework/makers/{maker}', 'closed before', 'technician', ['maker' => '1'], $name)
            ->send('PATCH /api/framework/makers/{maker}', 'missing', 'technician', ['maker' => '99'], $name)
            ->change('PATCH /api/framework/makers/{maker}', 'every field', 'technician', $printers, [...$name, 'country' => 'nl', 'website' => 'https://harbour.example.com', 'closed_on' => null])
            ->change('PATCH /api/framework/makers/{maker}', 'closes', 'technician', $printers, ['closed_on' => '2026-11-30']);
    }

    private static function inventory(self $run): self
    {
        $router = ['device' => '00dc75f8-1e00-7000-9be5-882e25796834'];

        return $run
            ->refused('GET /api/framework/inventory/devices', 'technician')
            ->get('/api/framework/inventory/devices', 'first page', 'technician')
            ->get('/api/framework/inventory/devices', 'next page, with makers', 'technician', query: ['include' => ['maker'], 'page' => ['2']])
            ->get('/api/framework/inventory/devices', 'some fields', 'technician', query: ['fields[devices]' => ['name'], 'fields[makers]' => ['country'], 'include' => ['maker,storeroom']])
            ->refused('GET /api/framework/inventory/devices/{device}', 'technician', $router)
            ->get('/api/framework/inventory/devices/{device}', 'bare', 'technician', $router)
            ->get('/api/framework/inventory/devices/{device}', 'with its maker', 'technician', $router, ['include' => ['maker,storeroom']])
            ->get('/api/framework/inventory/devices/{device}', 'unknown include', 'technician', $router, ['include' => ['loans']])
            ->get('/api/framework/inventory/devices/{device}', 'missing', 'technician', ['device' => '019b0000-0000-7000-8000-000000000000']);
    }

    /**
     * The signature in a link is made again for each request.
     */
    private static function uploads(self $run): self
    {
        $scan = ['path' => '019ad92f-89c0-7001-8000-000000000001/scan.tif'];
        $signature = ['signature' => [str_repeat('0', 64)]];
        $upload = ['expires' => ['1796117700'], 'upload' => ['1']] + $signature;

        return $run
            ->change('POST /api/framework/uploads', 'signed, and then used', 'technician', [], ['name' => 'scan.tif', 'type' => 'image/tiff'])
            ->text('PUT /uploads/{path}', 'signed upload', 'guest', $scan, 'II*', $upload)
            ->text('PUT /uploads/{path}', 'unsigned', 'guest', $scan, 'II*')
            ->text('PUT /uploads/{path}', 'signed to look at it', 'guest', $scan, 'II*', ['expires' => ['1796121000']] + $signature)
            ->get('/uploads/{path}', 'signed', 'guest', $scan, ['expires' => ['1796121000']] + $signature)
            ->get('/uploads/{path}', 'unsigned', 'guest', $scan)
            ->get('/uploads/{path}', 'missing', 'guest', ['path' => 'nothing.tif'], ['expires' => ['1796121000']] + $signature);
    }

    private static function guides(self $run): self
    {
        $intro = ['path' => 'en/line 1/intro.mp3'];

        return $run
            ->get('/api/framework/guides/{path}', 'audio', 'guest', $intro)
            ->get('/api/framework/guides/{path}', 'part of it', 'guest', $intro, headers: ['Range' => 'bytes=10-16'])
            ->get('/api/framework/guides/{path}', 'a draft', 'guest', ['path' => 'en/notes.draft'])
            ->get('/api/framework/guides/{path}', 'out of the guides', 'guest', ['path' => 'en/../../transcripts/en.txt'])
            ->get('/api/framework/guides/{path}', 'missing', 'guest', ['path' => 'en/none.mp3'])
            ->get('/api/framework/transcripts/{language}', 'text', 'guest', ['language' => 'en'])
            ->get('/api/framework/transcripts/{language}', 'captions', 'guest', ['language' => 'en'], headers: ['Accept' => 'text/vtt'])
            ->get('/api/framework/transcripts/{language}', 'missing', 'guest', ['language' => 'xx']);
    }

    private static function guidesSwitchedOff(self $run): self
    {
        return $run
            ->get('/api/framework/guides/{path}', 'switched off', 'guest', ['path' => 'en/line 1/intro.mp3'])
            ->get('/api/framework/transcripts/{language}', 'switched off', 'guest', ['language' => 'en']);
    }

    /**
     * The same request from everybody whom a route of the staff turns away.
     *
     * @param  array<string, string>  $parameters
     * @param  array<string, mixed>|null  $body
     */
    private function refused(string $route, string $role, array $parameters = [], ?array $body = null): self
    {
        return $this
            ->send($route, 'guest', 'guest', $parameters, $body)
            ->send($route, 'wrong scope', "{$role}, without scopes", $parameters, $body)
            ->send($route, 'customer', 'customer', $parameters, $body);
    }

    /**
     * @param  array<string, string>  $parameters
     * @param  array<string, list<string>>  $query
     * @param  array<string, string>  $headers
     */
    private function get(string $path, string $case, string $as, array $parameters = [], array $query = [], array $headers = []): self
    {
        return $this->send("GET {$path}", $case, $as, $parameters, null, $query, $headers);
    }

    /**
     * @param  array<string, string>  $parameters
     * @param  array<string, list<string>>  $query
     */
    private function text(string $route, string $case, string $as, array $parameters, string $body, array $query = []): self
    {
        return $this->send($route, $case, $as, $parameters, $body, $query, ['Content-Type' => 'image/tiff', 'Content-Length' => (string) strlen($body)]);
    }

    /**
     * What comes after this one needs what it changed.
     *
     * @param  array<string, string>  $parameters
     * @param  array<string, mixed>|null  $body
     */
    private function change(string $route, string $case, string $as, array $parameters = [], ?array $body = null): self
    {
        $this->send($route, $case, $as, $parameters, $body);
        $this->given = ["case: {$route}: {$case}"];

        return $this;
    }

    /**
     * @param  array<string, string>  $parameters
     * @param  array<string, mixed>|string|null  $body
     * @param  array<string, list<string>>  $query
     * @param  array<string, string>  $headers
     */
    private function send(string $route, string $case, string $as, array $parameters = [], array|string|null $body = null, array $query = [], array $headers = []): self
    {
        [$method, $path] = explode(' ', $route);
        $headers += ['Accept' => 'application/json'] + ($body === null ? [] : ['Content-Type' => 'application/json']);
        $this->entries[] = new Entry($case, $method, $path, $this->run, $as, $this->given, $parameters, $query, $headers, is_array($body) ? (object) $body : $body);

        return $this;
    }
}
