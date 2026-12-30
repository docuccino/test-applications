<?php

declare(strict_types=1);

use App\Billing\PayInvoice;
use App\Enums\InvoiceStatus;
use App\Models\Customer;
use App\Models\Invoice;
use App\Models\Payment;
use App\Models\Ticket;
use App\Webhooks\Signature;
use Illuminate\Support\Facades\DB;
use Illuminate\Testing\TestResponse;
use Symfony\Component\HttpFoundation\Response;

use function Pest\Laravel\call;
use function Pest\Laravel\freezeTime;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travel;

/**
 * @return TestResponse<Response>
 */
function mailIn(mixed ...$fields): TestResponse
{
    config(['helpdesk.integration_key' => 'integration-key']);

    return postJson('/api/inbound/emails', [
        'message_id' => '018f3c5e-8f5a-7c3e-9b1a-0242ac120002', 'from' => 'kim@example.com', 'subject' => 'Help', 'text' => 'It broke.',
        'received_at' => '2026-12-01T09:00:00Z', 'sender_ip' => '192.0.2.1', ...$fields,
    ], ['X-Integration-Key' => 'integration-key']);
}

/**
 * @return TestResponse<Response>
 */
function paymentEvent(string $body, ?string $signature = null): TestResponse
{
    config(['helpdesk.payments_secret' => 'secret']);

    return call('POST', '/api/inbound/payments', server: [
        'CONTENT_TYPE' => 'application/json', 'HTTP_ACCEPT' => 'application/json',
        'HTTP_X_PAYMENT_SIGNATURE' => $signature ?? Signature::of('secret', now()->getTimestamp(), $body),
    ], content: $body);
}

/** An invoice that is being paid, with a key of a client. */
function paying(string $key = 'a'): Invoice
{
    $invoice = Invoice::factory()->create(['status' => InvoiceStatus::Paying]);
    Payment::query()->create(['invoice_id' => $invoice->id, 'idempotency_key' => $key, 'charging_until' => now()->addMinute()]);

    return $invoice;
}

it('makes one ticket of a mail that comes twice', function () {
    Customer::factory()->create(['email' => 'kim@example.com']);

    $reference = mailIn()->assertAccepted()->json('reference');
    mailIn(subject: 'Other words')->assertAccepted()->assertJsonPath('reference', $reference);
    Ticket::query()->firstOrFail()->delete();
    mailIn()->assertAccepted()->assertJsonPath('reference', $reference);

    expect(Ticket::withTrashed()->count())->toBe(1);
});

it('makes one ticket of a mail that comes twice at once', function () {
    $customer = Customer::factory()->create(['email' => 'kim@example.com']);
    $raced = false;
    DB::connection()->beforeStartingTransaction(function () use ($customer, &$raced): void {
        if (! $raced) {
            $raced = true;
            Ticket::factory()->for($customer)->create(['message_id' => '018f3c5e-8f5a-7c3e-9b1a-0242ac120002', 'reference' => 'HD-000001']);
        }
    });

    mailIn()->assertAccepted()->assertExactJson(['reference' => 'HD-000001']);
    expect($raced)->toBeTrue()->and(Ticket::query()->count())->toBe(1);
});

it('takes no mail from strangers or from customers that were deleted', function () {
    Customer::factory()->create(['email' => 'kim@example.com'])->delete();

    mailIn()->assertUnprocessable();
    mailIn(from: ['a'])->assertUnprocessable()->assertJsonValidationErrors('from');
    expect(Ticket::query()->count())->toBe(0);
});

it('lets nobody in as long as there is no key and no secret', function () {
    config(['helpdesk.integration_key' => null, 'helpdesk.payments_secret' => null]);
    postJson('/api/inbound/emails', [], ['X-Integration-Key' => ''])->assertUnauthorized();
    postJson('/api/inbound/emails', [], ['X-Integration-Key' => 'x'])->assertForbidden();
    postJson('/api/inbound/payments', [], ['X-Payment-Signature' => Signature::of('', now()->getTimestamp(), '[]')])->assertUnauthorized();
});

it('knows its own signature, of this body and of lately', function (string $signature, string $secret, bool $matches) {
    freezeTime();
    expect(Signature::matches(strtr($signature, ['{now}' => Signature::of('secret', now()->getTimestamp(), 'body')]), $secret, 'body'))->toBe($matches);
})->with([
    'right' => ['{now}', 'secret', true],
    'another secret' => ['{now}', 'other', false],
    'no secret' => ['{now}', '', false],
    'nothing' => ['', 'secret', false],
    'more behind it' => ["{now}\n", 'secret', false],
    'no time' => ['v1=00', 'secret', false],
    'no number' => ['t=x,v1=00', 'secret', false],
]);

it('refuses a signature that is old, or ahead', function (int $seconds, bool $matches) {
    freezeTime();
    expect(Signature::matches(Signature::of('secret', now()->getTimestamp() + $seconds, 'body'), 'secret', 'body'))->toBe($matches);
})->with([[-300, true], [300, true], [-301, false], [301, false]]);

it('refuses what is not signed, or too large', function () {
    $body = '{"id":"a","type":"payment.succeeded","invoice":"'.Invoice::factory()->create()->number.'"}';
    paymentEvent($body, Signature::of('secret', now()->getTimestamp(), $body.' '))->assertUnauthorized();
    paymentEvent($body.str_repeat(' ', 16384))->assertStatus(413);
    expect(Invoice::query()->where('status', InvoiceStatus::Paid)->exists())->toBeFalse();
});

it('frees an invoice only for the attempt that failed', function (string $key, InvoiceStatus $status) {
    $invoice = paying();
    paymentEvent((string) json_encode([
        'id' => 'evt', 'type' => 'payment.failed', 'invoice' => $invoice->number, 'key' => str_replace('{id}', $invoice->id, $key),
    ]))->assertAccepted()->assertJsonPath('status', $status->value);
})->with([
    ['{id}:a', InvoiceStatus::Sent], ['{id}:b', InvoiceStatus::Paying], ['a', InvoiceStatus::Paying], ['{id}:{id}:a', InvoiceStatus::Paying],
    ['00000000-0000-0000-0000-000000000001:a', InvoiceStatus::Paying],
]);

it('keeps a payment that went well, whatever comes later', function () {
    $invoice = paying();
    $of = fn (string $type) => (string) json_encode(['id' => 'evt', 'type' => $type, 'invoice' => $invoice->number, 'key' => "{$invoice->id}:a"]);

    paymentEvent($of('payment.succeeded'))->assertJsonPath('status', 'paid');
    $paid = $invoice->refresh()->paid_at;
    paymentEvent($of('payment.failed'))->assertJsonPath('status', 'paid');
    travel(1)->minutes();
    paymentEvent($of('payment.succeeded'))->assertJsonPath('status', 'paid');

    expect($paid)->not->toBeNull()->and($invoice->refresh()->paid_at)->toEqual($paid);
});

it('gives the receipt of a payment that the provider told us about first', function () {
    $invoice = Invoice::factory()->create();
    $first = app(PayInvoice::class)($invoice, 'a', 'tok_visa');
    paymentEvent((string) json_encode(['id' => 'evt', 'type' => 'payment.failed', 'invoice' => $invoice->number, 'key' => "{$invoice->id}:a"]))->assertJsonPath('status', 'paid');

    expect(app(PayInvoice::class)($invoice->refresh(), 'a', 'tok_visa'))->toBe($first);
});

it('brings no draft or void invoice to life', function (InvoiceStatus $status) {
    $invoice = Invoice::factory()->create(['status' => $status]);
    paymentEvent('{"id":"evt","type":"payment.succeeded","invoice":"'.$invoice->number.'"}')->assertAccepted()->assertJsonPath('status', $status->value);
})->with([InvoiceStatus::Draft, InvoiceStatus::Void]);
