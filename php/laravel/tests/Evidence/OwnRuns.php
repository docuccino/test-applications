<?php

declare(strict_types=1);

namespace Tests\Evidence;

/**
 * The requests to routes that go/laravel does not have. They need the data of helpdesk.json too.
 */
final class OwnRuns
{
    private const string LEE = '{"sub":"1","name":"Lee Marsh","email":"lee@example.com","email_verified":true}';

    private const array PLAN = [
        'place' => ['type' => 'on_site', 'room' => 'Server room, second floor', 'needs_badge' => true],
        'starts_at' => '2026-12-02T09:00:00Z',
        'ends_at' => '2026-12-02T10:30:00Z',
        'note' => 'Bring the long ladder.',
    ];

    private const array ORDER = [
        'way' => 'in_house',
        'warranty' => false,
        'price_limit' => 15000,
        'contact' => ['email' => 'andres.bins@example.org', 'phone' => '+31201234567'],
        'accessories' => ['charger', 'cable'],
        'parts' => [['number' => 'PSU-12V', 'quantity' => 1], ['number' => 'FAN-80', 'quantity' => 2]],
    ];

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
            self::visits(new self('visits', ['data: makers', 'data: makers 2', 'data: inbound mail'])),
            self::calendar(new self('calendar of visits', ['data: makers', 'data: makers 2', 'data: inbound mail'])),
            self::networks(new self('networks of devices', ['data: makers', 'data: makers 2'])),
            self::workOrders(new self('work orders', ['data: makers', 'data: makers 2'])),
            (new self('articles as text', ['data: articles']))->get('/api/framework/articles/{article}/text', 'published', 'guest', ['article' => 'reset-a-password'])->get('/api/framework/articles/{article}/text', 'missing', 'guest', ['article' => 'nothing']),
            (new self('maintenance', ['the application is down for maintenance']))->get('/api/framework/screens/greeting', 'down for maintenance', 'guest'),
            (new self('hosts', []))->get('/up', 'on a host that is not ours', 'guest', headers: ['Host' => 'www.example.org']),
            (new self('codes that somebody guesses', ['10 times: GET /api/framework/work-orders/track/AAAA-AAAA-AAAA null, as guest']))->get('/api/framework/work-orders/track/{tracked}', 'one guess too many', 'guest', ['tracked' => 'AAAA-AAAA-AAAA']),
            self::parts(new self('spare parts of Laravel for PHP', ['data: refusals', 'data: refusals 2'])),
            self::social(new self('sign-in with Google', ['data: social sign-in', 'Google says: '.self::LEE])),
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
            ->get('/api/framework/search/makers', 'two found', 'technician', query: ['q' => ['ligh']])
            ->get('/api/framework/search/makers', 'found by its website, in a country', 'technician', query: ['q' => ['example.com'], 'country' => ['NL']])
            ->refused('GET /api/framework/makers/lookup', 'technician')
            ->get('/api/framework/makers/lookup', 'two at once', 'technician', query: ['ids[]' => ['1', '2']])
            ->get('/api/framework/makers/lookup', 'one is missing', 'technician', query: ['ids[]' => ['1', '99']])
            ->get('/api/framework/makers/lookup', 'none named', 'technician')
            ->get('/api/framework/makers', 'there in a year', 'technician', query: ['filter[active_in]' => ['1990']])
            ->get('/api/framework/makers', 'not a year', 'technician', query: ['filter[active_in]' => ['soon']])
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
            ->get('/api/framework/inventory/devices', 'next page, with makers', 'technician', query: ['include' => ['maker'], 'per_page' => ['3'], 'page' => ['2']])
            ->get('/api/framework/inventory/devices', 'too many at once', 'technician', query: ['per_page' => ['101']])
            ->get('/api/framework/inventory/devices', 'some fields', 'technician', query: ['fields[devices]' => ['name'], 'fields[makers]' => ['country'], 'include' => ['maker,storeroom']])
            ->refused('GET /api/framework/inventory/devices/{device}', 'technician', $router)
            ->get('/api/framework/inventory/devices/{device}', 'bare', 'technician', $router)
            ->get('/api/framework/inventory/devices/{device}', 'with its maker', 'technician', $router, ['include' => ['maker,storeroom']])
            ->get('/api/framework/inventory/devices/{device}', 'unknown include', 'technician', $router, ['include' => ['loans']])
            ->get('/api/framework/inventory/devices/{device}', 'missing', 'technician', ['device' => '019b0000-0000-7000-8000-000000000000']);
    }

    private static function visits(self $run): self
    {
        $studio = ['customer' => '00dc6f51-3c80-7000-aae6-783f4fbde91b'];
        $nobody = ['customer' => '019b0000-0000-7000-8000-000000000000'];
        $first = ['visit' => '01a230f0-89c0-7001-8000-000000000001'];
        $plan = self::PLAN;

        return $run
            ->refused('POST /api/framework/customers/{customer}/visits', 'technician', $studio, $plan)
            ->send('POST /api/framework/customers/{customer}/visits', 'wrong', 'technician', $studio, ['place' => ['type' => 'on_site'], 'starts_at' => '2026-11-30T09:00:00Z', 'ends_at' => 'later', 'note' => str_repeat('x', 501)])
            ->send('POST /api/framework/customers/{customer}/visits', 'ends before it starts', 'technician', $studio, [...$plan, 'ends_at' => $plan['starts_at']])
            ->send('POST /api/framework/customers/{customer}/visits', 'unknown place', 'technician', $studio, [...$plan, 'place' => ['type' => 'moon']])
            ->send('POST /api/framework/customers/{customer}/visits', 'empty body', 'technician', $studio, [])
            ->send('POST /api/framework/customers/{customer}/visits', 'missing customer', 'technician', $nobody, $plan)
            ->change('POST /api/framework/customers/{customer}/visits', 'on site', 'technician', $studio, $plan)
            ->send('POST /api/framework/customers/{customer}/visits', 'at the same time', 'technician', $studio, $plan)
            ->change('POST /api/framework/customers/{customer}/visits', 'remote', 'technician', $studio, ['place' => ['type' => 'remote', 'link' => 'https://meet.example.com/hd-42'], 'starts_at' => '2026-12-03T14:00:00Z', 'ends_at' => '2026-12-03T14:45:00Z'])
            ->refused('GET /api/framework/visits', 'technician')
            ->get('/api/framework/visits', 'first page', 'technician')
            ->get('/api/framework/visits', 'with who is part of it', 'technician', query: ['include' => ['customer,technician']])
            ->refused('GET /api/framework/visits/{visit}', 'technician', $first)
            ->get('/api/framework/visits/{visit}', 'bare', 'technician', $first)
            ->get('/api/framework/visits/{visit}', 'with its customer', 'technician', $first, ['include' => ['customer']])
            ->get('/api/framework/visits/{visit}', 'unknown include', 'technician', $first, ['include' => ['invoices']])
            ->get('/api/framework/visits/{visit}', 'cancelled', 'technician', ['visit' => $nobody['customer']])
            ->send('PUT /api/framework/visits/{visit}/done', 'before it begins', 'technician', $first, ['travel_minutes' => 25, 'summary' => 'The oven talks to the network again.'])
            ->refused('PUT /api/framework/visits/{visit}/done', 'technician', $first, ['travel_minutes' => 25])
            ->refused('PUT /api/framework/visits/{visit}/missed', 'technician', $first, ['travel_minutes' => 25])
            ->later('2026-12-02T18:00:00Z')
            ->send('PUT /api/framework/visits/{visit}/done', 'with a reason and without a summary', 'technician', $first, ['travel_minutes' => 25, 'reason' => 'Nobody was there.'])
            ->send('PUT /api/framework/visits/{visit}/missed', 'with a summary and without a reason', 'technician', $first, ['travel_minutes' => -1, 'summary' => 'Fixed.'])
            ->send('PUT /api/framework/visits/{visit}/done', 'cancelled', 'technician', ['visit' => $nobody['customer']], ['travel_minutes' => 25, 'summary' => 'Fixed.'])
            ->send('PUT /api/framework/visits/{visit}/missed', 'cancelled', 'technician', ['visit' => $nobody['customer']], ['travel_minutes' => 25, 'reason' => 'Nobody was there.'])
            ->send('PUT /api/framework/visits/{visit}/missed', 'nobody was there', 'technician', $first, ['travel_minutes' => 25, 'reason' => 'Nobody was there.'])
            ->change('PUT /api/framework/visits/{visit}/done', 'done', 'technician', $first, ['travel_minutes' => 25, 'summary' => 'The oven talks to the network again.'])
            ->refused('DELETE /api/framework/visits/{visit}', 'technician', $first)
            ->change('DELETE /api/framework/visits/{visit}', 'cancelled', 'technician', $first)
            ->send('DELETE /api/framework/visits/{visit}', 'cancelled before', 'technician', $first);
    }

    private static function social(self $run): self
    {
        $google = ['provider' => 'google'];
        $run->get('/auth/{provider}/redirect', 'to the provider', 'guest', $google)
            ->get('/auth/{provider}/redirect', 'a provider we do not have', 'guest', ['provider' => 'nothing'])
            ->get('/auth/{provider}/callback', 'the customer said no', 'guest', $google, ['error' => ['access_denied']])
            ->change('GET /auth/{provider}/callback', 'new customer', 'guest', $google)
            ->get('/auth/{provider}/callback', 'known customer', 'guest', $google);
        $run->given[] = 'Google says: {"sub":"2","name":"Kim Vale","email":"kim@example.com","email_verified":true}';
        $run->get('/auth/{provider}/callback', 'address has an account', 'guest', $google);
        $run->given[] = 'Google says: {"sub":"3","name":"Sam Hill","email":"sam@example.com","email_verified":false}';

        return $run->get('/auth/{provider}/callback', 'address not confirmed', 'guest', $google);
    }

    private static function parts(self $run): self
    {
        $first = ['part' => '01a230f0-89c0-7001-8000-000000000001'];
        $second = ['part' => '01a230f0-89c0-7002-8000-000000000002'];
        $nothing = ['part' => '019b0000-0000-7000-8000-000000000000'];
        $supply = ['number' => 'PSU-12V', 'name' => 'Power supply, 12 V', 'price' => '24.95', 'purchase_price' => '11.20', 'ordered_from' => 'orders@example.com', 'sold_until' => '2028-06-30'];
        $drawing = ['field' => 'drawing', 'name' => 'power supply.pdf', 'size' => 300];

        return $run
            ->refused('POST /api/framework/parts', 'admin and technician', [], $supply)
            ->form('POST /api/framework/parts', 'empty form', 'admin and technician', [])
            ->form('POST /api/framework/parts', 'every field wrong', 'admin and technician', ['number' => 'psu 12', 'name' => str_repeat('a', 101), 'price' => '1.999', 'purchase_price' => '-1', 'ordered_from' => 'nobody', 'sold_until' => '2020-01-01'], [['field' => 'drawing', 'name' => 'drawing.exe', 'size' => 10]])
            ->change('POST /api/framework/parts', 'without a drawing', 'admin and technician', [], ['number' => 'FAN-80', 'name' => 'Fan, 80 mm', 'price' => 9.5, 'purchase_price' => 4])
            ->form('POST /api/framework/parts', 'with a drawing', 'admin and technician', $supply, [$drawing])
            ->after('POST /api/framework/parts', 'with a drawing')
            ->form('POST /api/framework/parts', 'number is taken', 'admin and technician', $supply)
            ->refused('POST /api/framework/parts/{part}/deliveries', 'admin and technician', $first, ['quantity' => 5])
            ->send('POST /api/framework/parts/{part}/deliveries', 'none came', 'admin and technician', $first, ['quantity' => 0])
            ->send('POST /api/framework/parts/{part}/deliveries', 'missing', 'admin and technician', $nothing, ['quantity' => 5])
            ->change('POST /api/framework/parts/{part}/deliveries', 'five came', 'admin and technician', $first, ['quantity' => 5])
            ->refused('GET /api/framework/parts', 'admin and technician')
            ->get('/api/framework/parts', 'all of them', 'admin and technician')
            ->refused('GET /api/framework/parts/{part}', 'admin and technician', $second)
            ->get('/api/framework/parts/{part}', 'for a colleague', 'agent', $second)
            ->get('/api/framework/parts/{part}', 'for an administrator', 'admin and technician', $second)
            ->get('/api/framework/parts/{part}', 'missing', 'admin and technician', $nothing)
            ->refused('GET /api/framework/parts/{part}/drawing', 'admin and technician', $second)
            ->get('/api/framework/parts/{part}/drawing', 'a file', 'admin and technician', $second)
            ->get('/api/framework/parts/{part}/drawing', 'without a drawing', 'admin and technician', $first);
    }

    private static function workOrders(self $run): self
    {
        $router = ['device' => '00dc75f8-1e00-7000-9be5-882e25796834'];
        $away = ['order' => '01a230f0-89c0-7003-8000-000000000003'];
        $here = ['order' => '01a230f0-89c0-7004-8000-000000000004'];
        $nothing = ['order' => '019b0000-0000-7000-8000-000000000000'];
        $path = '/api/framework/work-orders/{order}';
        $test = ['finished_at' => '2026-12-01T09:00:00Z', 'passed' => true, 'firmware' => '4.2.0', 'checks' => [['name' => 'power', 'passed' => true, 'reading' => 11.9], ['name' => 'network', 'passed' => true]]];

        $run->change('POST /api/framework/parts', 'a fan', 'technician', [], ['number' => 'FAN-80', 'name' => 'Fan, 80 mm', 'price' => 9.5, 'purchase_price' => 4])
            ->change('POST /api/framework/parts', 'a power supply', 'technician', [], ['number' => 'PSU-12V', 'name' => 'Power supply, 12 V', 'price' => 24.95, 'purchase_price' => 11.2])
            ->change('POST /api/framework/parts/{part}/deliveries', 'one power supply', 'technician', ['part' => '01a230f0-89c0-7002-8000-000000000002'], ['quantity' => 1])
            ->send('POST /api/framework/devices/{device}/work-orders', 'not enough parts', 'technician', $router, self::ORDER)
            ->change('POST /api/framework/parts/{part}/deliveries', 'three fans', 'technician', ['part' => '01a230f0-89c0-7001-8000-000000000001'], ['quantity' => 3]);
        $run->refused('POST /api/framework/devices/{device}/work-orders', 'technician', $router, self::ORDER)
            ->send('POST /api/framework/devices/{device}/work-orders', 'empty body', 'technician', $router, [])
            ->send('POST /api/framework/devices/{device}/work-orders', 'sent away, with what is missing', 'technician', $router, ['way' => 'sent_away', 'warranty' => true, 'contact' => ['email' => 'andres.bins@example.org']])
            ->send('POST /api/framework/devices/{device}/work-orders', 'here, with what does not belong', 'technician', $router, [...self::ORDER, 'courier' => 'post', 'warranty_number' => 'NL-2024-77', 'contact' => ['fax' => '1'], 'accessories' => ['cable', 'cable', 'hammer']])
            ->send('POST /api/framework/devices/{device}/work-orders', 'parts over the limit', 'technician', $router, [...self::ORDER, 'price_limit' => 4000])
            ->send('POST /api/framework/devices/{device}/work-orders', 'a part that we do not have', 'technician', $router, [...self::ORDER, 'parts' => [['number' => 'LAMP', 'quantity' => 0]]])
            ->send('POST /api/framework/devices/{device}/work-orders', 'missing device', 'technician', ['device' => $nothing['order']], self::ORDER)
            ->change('POST /api/framework/devices/{device}/work-orders', 'sent away', 'technician', $router, ['way' => 'sent_away', 'courier' => 'post', 'collect_on' => '2026-12-04', 'battery_removed' => true, 'warranty' => true, 'warranty_number' => 'NL-2024-77', 'contact' => ['email' => 'andres.bins@example.org']])
            ->change('POST /api/framework/devices/{device}/work-orders', 'here', 'technician', $router, self::ORDER)
            ->refused('GET /api/framework/devices/{device}/work-orders', 'technician', $router)
            ->get('/api/framework/devices/{device}/work-orders', 'of one device', 'technician', $router)
            ->get('/api/framework/devices/{device}/work-orders', 'missing device', 'technician', ['device' => $nothing['order']])
            ->refused("GET {$path}", 'technician', $away)
            ->get($path, 'sent away', 'technician', $away)
            ->get($path, 'missing', 'technician', $nothing)
            ->refused('QUERY /api/framework/work-orders', 'technician', [], [])
            ->send('QUERY /api/framework/work-orders', 'some states, up to a price', 'technician', [], ['states' => ['waiting', 'in_progress'], 'price_from' => 1000, 'price_to' => 50000])
            ->send('QUERY /api/framework/work-orders', 'only up to a price', 'technician', [], ['price_to' => 50000])
            ->send('QUERY /api/framework/work-orders', 'everything', 'technician', [], [])
            ->send('QUERY /api/framework/work-orders', 'wrong', 'technician', [], ['states' => ['lost'], 'way' => 'by_air', 'price_from' => 10, 'price_to' => 10])
            ->refused('GET /api/framework/work-orders/export', 'technician')
            ->get('/api/framework/work-orders/export', 'all of them', 'technician')
            ->get('/api/framework/work-orders/track/{tracked}', 'a code that is wrong', 'guest', ['tracked' => 'AAAA-AAAA-AAAA'])
            ->refused("PUT {$path}/self-test", 'technician', $here, $test)
            ->send("PUT {$path}/self-test", 'wrong', 'technician', $here, ['passed' => 'yes', 'firmware' => 'new', 'checks' => [['name' => 'smell', 'passed' => true], ['reading' => -1]]])
            ->send("PUT {$path}/self-test", 'missing', 'technician', $nothing, $test)
            ->change("PUT {$path}/self-test", 'passed', 'technician', $here, $test);
        foreach (['PATCH', 'PUT'] as $method) {
            $run->refused("{$method} {$path}", 'technician', $here, ['state' => 'in_progress'])
                ->send("{$method} {$path}", 'wrong', 'technician', $here, ['state' => 'waiting', 'technician_id' => 2])
                ->send("{$method} {$path}", 'missing', 'technician', $nothing, ['state' => 'in_progress']);
        }

        return $run
            ->change("PATCH {$path}", 'begins', 'technician', $here, ['state' => 'in_progress'])
            ->change("PUT {$path}", 'finished', 'technician', $here, ['state' => 'finished'])
            ->get('/api/framework/work-orders/track/{tracked}', 'the code from the sticker', 'guest', ['tracked' => 'gjet-nn38-hak0'])
            ->send("PATCH {$path}", 'finished before', 'technician', $here, ['state' => 'in_progress'])
            ->send("DELETE {$path}", 'finished before', 'technician', $here)
            ->refused("DELETE {$path}", 'technician', $away)
            ->change("DELETE {$path}", 'gone', 'technician', $away)
            ->send("DELETE {$path}", 'missing', 'technician', $away);
    }

    private static function networks(self $run): self
    {
        $router = ['device' => '00dc75f8-1e00-7000-9be5-882e25796834'];
        $path = '/api/framework/devices/{device}/network';
        $network = ['address' => '192.0.2.20', 'name_servers' => ['192.0.2.1', '2001:db8::1'], 'vlan' => 12];

        return $run
            ->refused("GET {$path}", 'technician', $router)
            ->get($path, 'not connected', 'technician', $router)
            ->refused("POST {$path}", 'technician', $router, $network)
            ->send("POST {$path}", 'only the first mistake', 'technician', $router, ['address' => 'somewhere', 'vlan' => 9999])
            ->send("POST {$path}", 'a field that nobody knows', 'technician', $router, [...$network, 'gatway' => '192.0.2.1'])
            ->send("POST {$path}", 'empty body', 'technician', $router, [])
            ->change("POST {$path}", 'connected', 'technician', $router, $network)
            ->send("POST {$path}", 'connected before', 'technician', $router, $network)
            ->get($path, 'connected', 'technician', $router)
            ->refused("PATCH {$path}", 'technician', $router, ['vlan' => 13])
            ->send("PATCH {$path}", 'only one field', 'technician', $router, ['vlan' => 13])
            ->refused("PUT {$path}", 'technician', $router, $network)
            ->send("PUT {$path}", 'without an address', 'technician', $router, ['vlan' => 13])
            ->change("PUT {$path}", 'all of it', 'technician', $router, ['address' => 'automatic'])
            ->refused("DELETE {$path}", 'technician', $router)
            ->change("DELETE {$path}", 'disconnected', 'technician', $router)
            ->send("DELETE {$path}", 'not connected', 'technician', $router);
    }

    private static function calendar(self $run): self
    {
        $basic = fn (string $email, string $password) => ['Authorization' => 'Basic '.base64_encode("{$email}:{$password}"), 'Accept' => 'text/calendar'];
        $email = 'alex@example.com';

        return $run
            ->change('POST /api/framework/customers/{customer}/visits', 'for the calendar', 'technician', ['customer' => '00dc6f51-3c80-7000-aae6-783f4fbde91b'], self::PLAN)
            ->get('/api/framework/calendar.ics', 'no password', 'guest')
            ->get('/api/framework/calendar.ics', 'wrong password', 'guest', headers: $basic($email, 'guess'))
            ->get('/api/framework/calendar.ics', 'visits', 'technician, by password', headers: $basic($email, 'password'));
    }

    /**
     * The signature in a link is made again for each request.
     */
    private static function uploads(self $run): self
    {
        $scan = ['path' => '01a230f0-89c0-7001-8000-000000000001/scan.tif'];
        $signature = ['signature' => [str_repeat('0', 64)]];
        $upload = ['expires' => ['1796117700'], 'upload' => ['1']] + $signature;

        return $run
            ->change('POST /api/framework/uploads', 'signed, and then used', 'technician', [], ['name' => 'scan.tif', 'type' => 'image/tiff'])
            ->text('PUT /uploads/{path}', 'signed upload', 'guest', $scan, "II*\0", $upload)
            ->text('PUT /uploads/{path}', 'a page in place of a scan', 'guest', $scan, '<script>alert(1)</script>', $upload)
            ->text('PUT /uploads/{path}', 'unsigned', 'guest', $scan, "II*\0")
            ->text('PUT /uploads/{path}', 'signed to look at it', 'guest', $scan, "II*\0", ['expires' => ['1796121000']] + $signature)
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
     * @param  array<string, string>  $fields
     * @param  list<array{field: string, name: string, size: int}>  $files
     */
    private function form(string $route, string $case, string $as, array $fields, array $files = []): self
    {
        $form = ['fields' => (object) array_map(fn (string $value) => [$value], $fields), 'files' => array_map(fn (array $file) => (object) $file, $files)];

        return $this->send($route, $case, $as, [], $form, headers: ['Content-Type' => 'multipart/form-data']);
    }

    private function later(string $time): self
    {
        $this->given[] = "time: {$time}";

        return $this;
    }

    private function after(string $route, string $case): self
    {
        $this->given = ["case: {$route}: {$case}"];

        return $this;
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
