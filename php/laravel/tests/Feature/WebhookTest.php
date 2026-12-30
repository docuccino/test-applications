<?php

declare(strict_types=1);

use App\Models\Webhook;
use App\Rules\PublicUrl;
use App\Webhooks\PublicAddress;
use GuzzleHttp\Exception\ConnectException;
use GuzzleHttp\Psr7\Request as OutgoingRequest;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Http;
use Illuminate\Support\Facades\Validator;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\freezeTime;
use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

/**
 * @return array<array-key, mixed>
 */
function aWebhook(mixed ...$fields): array
{
    return ['url' => 'https://hooks.example.com/a', 'secret' => '0123456789abcdef', 'events' => ['ticket.created'], ...$fields];
}

it('knows which addresses are public', function (string $address, bool $public) {
    expect(PublicAddress::is($address))->toBe($public);
})->with([
    ...array_map(fn (string $address) => [$address, true], ['203.0.113.10', '8.8.8.8', '2001:db8::1', '2606:4700::1']),
    ...array_map(fn (string $address) => [$address, false], [
        '127.0.0.1', '10.0.0.1', '172.16.0.1', '192.168.1.1', '169.254.169.254', '100.64.0.1', '0.0.0.0', '224.0.0.1',
        '255.255.255.255', '198.18.0.1', '::1', '::', 'fe80::1', 'fd00::1', 'ff02::1', '::ffff:127.0.0.1', '::7f00:1',
        '64:ff9b::a00:1', '2002:a00:1::', '2001::1',
    ]),
]);

it('refuses a link that leads to a private network', function (string $url, bool $allowed) {
    expect(Validator::make(['url' => $url], ['url' => [new PublicUrl]])->passes())->toBe($allowed);
})->with([
    ['https://hooks.example.com/a', true], ['https://203.0.113.10/', true],
    ['https://localhost/', false], ['https://LOCALHOST./', false], ['https://db/', false], ['https://db.internal/', false],
    ['https://printer.local/', false], ['https://127.0.0.1/', false], ['https://[::1]/', false], ['https://a.localhost/', false],
    ['https://[::ffff:10.0.0.1]/', false], ['https://user@127.0.0.1/', false],
]);

// A name may lead to a private address, and "127.1" is one that no check of the form knows.
it('does not connect to a private address', function (string $host) {
    expect(fn () => (new PublicAddress)(new OutgoingRequest('POST', "https://{$host}/"), []))->toThrow(ConnectException::class, 'not on the public internet');
})->with(['localhost', '127.1', '127.0.0.1', '[::1]']);

it('signs what it sends, and follows no redirect', function () {
    freezeTime();
    Http::fake(['hooks.example.com/*' => Http::response('', 302, ['Location' => 'http://127.0.0.1/'])]);
    $token = tokenOf(somebody(), 'webhooks:manage');
    postJson('/api/webhooks', aWebhook(headers: ['X-Team' => 'a']), $token)->assertCreated();

    postJson('/api/webhooks/1/deliveries', [], $token)->assertOk()->assertJson(['status' => 302, 'delivered' => false]);

    Http::assertSentCount(1);
    Http::assertSent(fn (Request $request) => $request->hasHeader('X-Team', 'a')
        && $request->hasHeader('X-Webhook-Signature', 't='.now()->getTimestamp().',v1='.hash_hmac('sha256', now()->getTimestamp().'.'.$request->body(), '0123456789abcdef')));
    expect(Webhook::query()->value('last_delivered_at'))->toBeNull();
});

it('keeps the secret to itself', function () {
    $token = tokenOf(somebody(), 'webhooks:manage');
    $answers = [
        postJson('/api/webhooks', aWebhook(), $token),
        getJson('/api/webhooks', $token),
        putJson('/api/webhooks/1', aWebhook(), $token),
    ];

    foreach ($answers as $answer) {
        expect($answer->assertSuccessful()->getContent())->not->toContain('0123456789abcdef', 'secret');
    }
    expect(DB::table('webhooks')->value('secret'))->not->toBe('0123456789abcdef');
});

it('shows nobody a webhook of somebody else', function () {
    postJson('/api/webhooks', aWebhook(user_id: 99), tokenOf(somebody(), 'webhooks:manage'))->assertCreated()->assertJson(['user_id' => 1]);
    $other = tokenOf(somebody(admin: true), '*');

    getJson('/api/webhooks', $other)->assertExactJson([]);
    // A bad form must not tell that there is one either.
    putJson('/api/webhooks/1', [], $other)->assertNotFound()->assertExactJson(['message' => 'Not Found']);
    postJson('/api/webhooks/1/deliveries', [], $other)->assertNotFound();
    deleteJson('/api/webhooks/1', [], $other)->assertNotFound();
    expect(Webhook::query()->count())->toBe(1);
});

it('refuses headers that are not of your own', function (array $headers) {
    postJson('/api/webhooks', aWebhook(headers: $headers), tokenOf(somebody(), 'webhooks:manage'))->assertUnprocessable();
})->with([
    [['Host' => 'a']], [['X-Webhook-Signature' => 'a']], [['x-webhook-a' => 'a']], [['X-A: b' => 'a']], [["X-A\n" => 'a']],
    [['X-A' => "a\r\nHost: b"]], [['X-A' => ['a']]], [['a']], [array_fill_keys(['X-1', 'X-2', 'X-3', 'X-4', 'X-5', 'X-6'], 'a')],
]);
