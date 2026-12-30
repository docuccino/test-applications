<?php

declare(strict_types=1);

use App\Billing\Gateway;
use App\Enums\InvoiceStatus;
use App\Enums\Role;
use App\Models\Customer;
use App\Models\Invoice;
use App\Models\Payment;
use Illuminate\Testing\TestResponse;
use Symfony\Component\HttpFoundation\Response;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\freezeTime;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travel;

/**
 * @return TestResponse<Response>
 */
function pay(Invoice $invoice, string $key, string $card = 'tok_visa'): TestResponse
{
    return postJson("/api/invoices/{$invoice->id}/payments", ['token' => $card], tokenOf(somebody(Role::Billing), 'billing:write') + ['Idempotency-Key' => $key]);
}

/**
 * @return array<array-key, mixed>
 */
function anInvoice(mixed ...$fields): array
{
    return [
        'customer_id' => Customer::factory()->create()->id, 'number' => '2027-0001', 'currency' => 'EUR', 'issued_on' => '2026-12-01', 'due_on' => '2026-12-31',
        'lines' => [['description' => 'Support', 'quantity' => 1, 'unit_price' => '10.00']],
        ...$fields,
    ];
}

/** An invoice that we left while its card was charged. */
function stopped(): Invoice
{
    $invoice = Invoice::factory()->create(['status' => InvoiceStatus::Paying]);
    Payment::query()->create(['invoice_id' => $invoice->id, 'idempotency_key' => 'a', 'charging_until' => now()->addMinute()]);

    return $invoice;
}

it('shows money to nobody else, and does not say which invoices there are', function (string $method, string $path) {
    $id = Invoice::factory()->create()->id;
    foreach ([$id, '00000000-0000-0000-0000-000000000001'] as $one) {
        $address = str_replace('{id}', $one, $path);
        json($method, $address, [], tokenOf(somebody(Role::Supervisor), '*'))->assertForbidden()->assertExactJson(['message' => 'Ask the billing team for access.']);
        json($method, $address, [], tokenOf(somebody(Role::Billing), 'customers:read', 'admin'))->assertForbidden();
    }
})->with([
    ['GET', '/api/invoices'], ['POST', '/api/invoices'], ['GET', '/api/invoices/{id}'], ['DELETE', '/api/invoices/{id}'],
    ['GET', '/api/invoices/{id}/download'], ['POST', '/api/invoices/{id}/payments'],
]);

it('has no customer in an invoice for a token that may not read them', function () {
    $invoice = Invoice::factory()->create();
    $token = tokenOf(somebody(Role::Billing), 'billing:read');

    getJson('/api/invoices', $token)->assertOk()->assertJsonMissingPath('data.0.customer');
    getJson("/api/invoices/{$invoice->id}", $token)->assertOk()->assertJsonMissingPath('customer');
    deleteJson("/api/invoices/{$invoice->id}", [], $token)->assertForbidden();
});

it('makes the total and the status itself', function () {
    $lines = [['description' => 'A', 'quantity' => 3, 'unit_price' => '0.10', 'invoice_id' => 'x'], ['description' => 'B', 'quantity' => 1, 'unit_price' => '0.20']];

    postJson('/api/invoices', anInvoice(total: '0.01', status: 'paid', paid_at: '2026-01-01', lines: $lines), tokenOf(somebody(Role::Billing), 'billing:write'))
        ->assertCreated()->assertJson(['total' => '0.5', 'status' => 'sent', 'paid_at' => null]);
});

it('refuses an invoice that makes no sense', function (array $fields, string $error) {
    postJson('/api/invoices', anInvoice(...$fields), tokenOf(somebody(Role::Billing), 'billing:write'))
        ->assertUnprocessable()->assertHeader('Content-Type', 'application/problem+json')->assertJsonPath('invalid_params.0.name', $error);
})->with([
    [['lines' => 'a'], 'lines'], [['lines' => ['a']], 'lines.0'], [['lines' => [['description' => 'A', 'quantity' => 1, 'unit_price' => '-1.00']]], 'lines.0.unit_price'],
    [['lines' => [['description' => 'A', 'quantity' => 1.5, 'unit_price' => '1.00']]], 'lines.0.quantity'], [['number' => "2027-0001\n1"], 'number'],
    [['customer_id' => ['a']], 'customer_id'], [['currency' => ['EUR']], 'currency'], [['due_on' => ['a']], 'due_on'],
]);

it('bills nobody who was deleted', function () {
    $customer = Customer::factory()->create();
    $customer->delete();

    postJson('/api/invoices', anInvoice(customer_id: $customer->id), tokenOf(somebody(Role::Billing), 'billing:write'))->assertJsonPath('invalid_params.0.name', 'customer_id');
});

it('takes one key for two invoices as two payments', function () {
    [$one, $two] = Invoice::factory(2)->create();

    expect(pay($one, 'attempt-1')->assertCreated()->json('transaction'))->not->toBe(pay($two, 'attempt-1')->assertCreated()->json('transaction'));
});

it('asks again when there was no answer, and takes no other payment', function () {
    $invoice = Invoice::factory()->create();

    pay($invoice, 'a', 'tok_timeout')->assertServiceUnavailable()->assertHeader('Retry-After', '30');
    pay($invoice, 'b')->assertConflict();
    deleteJson("/api/invoices/{$invoice->id}", [], tokenOf(somebody(Role::Billing), 'billing:write'))->assertConflict();
    pay($invoice, 'a', 'tok_timeout')->assertCreated();
    expect($invoice->refresh()->status)->toBe(InvoiceStatus::Paid);
});

it('goes on with a payment that stopped, for its own key only', function () {
    freezeTime();
    $invoice = stopped();
    pay($invoice, 'a')->assertConflict();
    travel(2)->minutes();

    pay($invoice, 'b')->assertConflict();
    pay($invoice, 'a')->assertCreated();
});

// Two requests at once: the second one comes while the gateway has the first.
it('charges once for two requests at once', function (string $second) {
    $invoice = Invoice::factory()->create();
    $gateway = new class implements Gateway
    {
        public int $charged = 0;

        public ?Closure $meanwhile = null;

        public function charge(string $key, string $token, string $amount, string $currency): string
        {
            $this->charged++;
            $meanwhile = $this->meanwhile;
            $this->meanwhile = null;
            $meanwhile?->__invoke();

            return 'txn_1';
        }
    };
    $gateway->meanwhile = fn () => pay($invoice, $second)->assertConflict();
    app()->instance(Gateway::class, $gateway);

    pay($invoice, 'a')->assertCreated();
    expect($gateway->charged)->toBe(1);
})->with(['a', 'b']);

it('answers an unknown error of the gateway without its words, and keeps the invoice', function () {
    $invoice = Invoice::factory()->create();
    $gateway = Mockery::mock(Gateway::class);
    $gateway->shouldReceive('charge')->andThrow(new RuntimeException('secret of the gateway'));
    app()->instance(Gateway::class, $gateway);

    expect(pay($invoice, 'a')->assertServerError()->getContent())->not->toContain('secret');
    expect($invoice->refresh()->status)->toBe(InvoiceStatus::Paying);
});

it('answers a strange query without an error of its own', function (string $query) {
    Invoice::factory()->create();

    getJson("/api/invoices?{$query}", tokenOf(somebody(Role::Billing), '*'))->assertOk()->assertJsonPath('per_page', 15);
})->with(['status[]=paid', 'per_page[]=1', 'per_page=-1', 'per_page=1e2', 'overdue[a]=b', 'page[]=2']);
