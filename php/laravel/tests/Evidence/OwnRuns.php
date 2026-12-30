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
     * @param  array<string, mixed>|null  $body
     * @param  array<string, list<string>>  $query
     * @param  array<string, string>  $headers
     */
    private function send(string $route, string $case, string $as, array $parameters = [], ?array $body = null, array $query = [], array $headers = []): self
    {
        [$method, $path] = explode(' ', $route);
        $headers += ['Accept' => 'application/json'] + ($body === null ? [] : ['Content-Type' => 'application/json']);
        $this->entries[] = new Entry($case, $method, $path, $this->run, $as, $this->given, $parameters, $query, $headers, $body === null ? null : (object) $body);

        return $this;
    }
}
