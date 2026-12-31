<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Category;
use App\Models\Credit;
use App\Models\Customer;
use App\Models\Device;
use App\Models\Invoice;
use App\Models\Team;
use App\Models\Ticket;
use Illuminate\Support\Facades\DB;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;
use function Pest\Laravel\travelTo;

it('keeps the right of an administrator who gets another role', function () {
    $boss = somebody(admin: true);
    $other = somebody(admin: true);
    $token = tokenOf($boss, 'admin');

    foreach ([['role' => 'supervisor'], ['role' => 'supervisor', 'admin' => null]] as $form) {
        putJson("/api/admin/users/{$other->id}/role", $form, $token)->assertOk()->assertJsonPath('admin', true);
    }
    putJson("/api/admin/users/{$other->id}/role", ['role' => 'supervisor', 'admin' => false], $token)->assertOk()->assertJsonPath('admin', false);
    putJson("/api/admin/users/{$boss->id}/role", ['role' => 'billing'], $token)->assertOk()->assertJsonPath('admin', true);
    foreach ([false, 0, '0'] as $no) {
        putJson("/api/admin/users/{$boss->id}/role", ['role' => 'billing', 'admin' => $no], $token)->assertJsonValidationErrorFor('admin');
    }
    expect($boss->refresh()->is_admin)->toBeTrue();
});

it('counts what staff still has to do', function () {
    $boss = somebody(admin: true);
    foreach (TicketStatus::cases() as $status) {
        Ticket::factory()->for($boss, 'assignee')->create(['status' => $status]);
    }
    Ticket::factory()->for(somebody(Role::Customer), 'assignee')->create();

    getJson('/api/admin/reports/workload', tokenOf($boss, 'admin'))->assertExactJson([['agent' => $boss->name, 'open' => 2]]);
});

it('begins the workload with whoever has most to do, not with whoever did most', function () {
    [$boss, $busy] = [somebody(admin: true), somebody()];
    Ticket::factory()->count(3)->for($boss, 'assignee')->create(['status' => TicketStatus::Closed]);
    Ticket::factory()->for($boss, 'assignee')->create(['status' => TicketStatus::Open]);
    Ticket::factory()->count(2)->for($busy, 'assignee')->create(['status' => TicketStatus::Open]);

    getJson('/api/admin/reports/workload', tokenOf($boss, 'admin'))->assertExactJson([['agent' => $busy->name, 'open' => 2], ['agent' => $boss->name, 'open' => 1]]);
});

it('gives every team a name and an address of its own', function () {
    $token = tokenOf(somebody(admin: true), '*');
    $make = fn (string $name) => postJson('/api/teams', ['name' => $name], $token);
    $rename = fn (string $name) => patchJson('/api/teams/second-line', ['name' => $name], $token);
    $make('First line')->assertCreated();
    $make('Second line')->assertCreated();
    foreach (['First-line!', 'FIRST LINE', '?!'] as $name) {
        $make($name)->assertJsonValidationErrorFor('name');
        $rename($name)->assertJsonValidationErrorFor('name');
    }
    $rename('Second Line')->assertOk();
    $rename('Third line')->assertOk()->assertJsonPath('data.slug', 'second-line');
    // The new name is taken, and so is the address that the team kept.
    $make('third line')->assertJsonValidationErrorFor('name');
    $make('Second line')->assertJsonValidationErrorFor('name');
});

it('has no customer in a team', function () {
    $team = Team::factory()->create();
    postJson("/api/teams/{$team->slug}/members", ['user_id' => somebody(Role::Customer)->id, 'role' => 'agent'], tokenOf(somebody(admin: true), '*'))
        ->assertJsonValidationErrorFor('user_id');
});

it('keeps notes that were not sent', function () {
    $customer = Customer::factory()->create();
    $customer->forceFill(['internal_notes' => 'Call after ten.'])->save();
    $token = tokenOf(somebody(), '*');
    $form = ['name' => 'Kim Vale', 'email' => $customer->email, 'plan' => 'free', 'address' => [
        'line1' => '2 High Street', 'city' => 'Riverton', 'postal_code' => '9876 ZX', 'country' => 'NL',
    ]];

    putJson("/api/customers/{$customer->id}", $form, $token)->assertOk();
    expect($customer->refresh()->internal_notes)->toBe('Call after ten.');
    putJson("/api/customers/{$customer->id}", ['notes' => null, ...$form], $token)->assertOk();
    expect($customer->refresh()->internal_notes)->toBeNull();
});

it('keeps a category that has others below it', function () {
    $above = Category::factory()->create();
    Category::factory()->create(['parent_id' => $above->id]);
    deleteJson("/api/categories/{$above->id}", [], tokenOf(somebody(admin: true), '*'))->assertConflict();
});

it('shows cents in the text of an invoice', function () {
    $form = ['customer_id' => Customer::factory()->create()->id, 'number' => '2027-0001', 'currency' => 'EUR', 'issued_on' => '2026-12-01', 'due_on' => '2026-12-31'];
    $token = tokenOf(somebody(Role::Billing), '*');
    $send = fn (string $price) => postJson('/api/invoices', [...$form, 'lines' => [['description' => 'Setup', 'quantity' => 1000, 'unit_price' => $price]]], $token);

    $send('100000.01')->assertUnprocessable();
    $send('10.00')->assertCreated();
    expect(get('/api/invoices/'.Invoice::query()->sole()->id.'/download', $token)->streamedContent())
        ->toContain("1000 x Setup: 10000.00\n", "Total: EUR 10000.00\n");
});

it('has only the charges of its month in a statement', function () {
    travelTo('2026-12-10 09:00:00');
    $credit = Credit::factory()->create();
    foreach (['2026-09-30 23:59:59', '2026-10-01 00:00:00', '2026-10-31 23:59:59', '2026-11-01 00:00:00'] as $at) {
        DB::table('credit_charges')->insert(['credit_id' => $credit->id, 'amount' => 100, 'reference' => $at, 'created_at' => $at, 'updated_at' => $at]);
    }

    expect(getJson("/api/credits/{$credit->id}/statements/2026-10", tokenOf(somebody(Role::Billing), '*'))->json('credit.charges.*.reference'))
        ->toBe(['2026-10-01 00:00:00', '2026-10-31 23:59:59']);
});

it('refuses a value of a device that cannot be', function (string $value) {
    $device = Device::factory()->create();
    patchJson("/api/v2/devices/{$device->id}", ['replacement_value' => $value], tokenOf(somebody(Role::Technician), '*'))
        ->assertJsonValidationErrorFor('replacement_value');
})->with(['10.123', '1000000.01', '-0.01', '1e3']);
