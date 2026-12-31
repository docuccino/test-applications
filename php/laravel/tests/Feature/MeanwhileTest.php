<?php

declare(strict_types=1);

use App\Actions\OpenTicket;
use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Article;
use App\Models\Category;
use App\Models\Customer;
use App\Models\Device;
use App\Models\Invoice;
use App\Models\Loan;
use App\Models\Slot;
use App\Models\Tag;
use App\Models\Team;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\ModelNotFoundException;
use Illuminate\Database\Events\QueryExecuted;
use Illuminate\Support\Facades\DB;
use Symfony\Component\HttpKernel\Exception\HttpException;

use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\travel;
use function Pest\Laravel\travelTo;

/**
 * What another request does between the checks of this one and its write.
 */
it('always leaves one administrator', function (string $column, mixed $value, string $method, string $path, array $form) {
    $left = somebody(admin: true);
    $second = somebody(admin: true);
    $token = tokenOf($second, 'admin');
    User::retrieved(function (User $user) use ($left, $second, $column, $value): void {
        if ($user->is($left)) {
            DB::table('users')->where('id', $second->id)->update([$column => $value]);
        }
    });

    json($method, "/api/admin/users/{$left->id}/{$path}", $form, $token)
        ->assertConflict()->assertJson(['message' => 'Your account changed a moment ago. Try again.']);
    $now = $left->refresh();
    expect($now->is_admin)->toBeTrue()->and($now->suspended_at)->toBeNull();
})->with([
    'no administrator any more' => ['is_admin', false],
    'suspended' => ['suspended_at', '2026-12-01 09:30:00'],
])->with([
    'role' => ['PUT', 'role', ['role' => 'agent', 'admin' => false]],
    'suspension' => ['POST', 'suspension', []],
]);

it('answers as the form does when somebody else was quicker', function (string $class, string $field, string $method, string $path, array $form) {
    $user = somebody(Role::Technician, admin: true);
    $change = $method !== 'POST';
    if (str_contains($path, 'invoices') || str_contains($path, 'customers')) {
        $user->forceFill(['role' => Role::Billing])->save();
    }
    $path = strtr($path, [
        '{team}' => Team::factory()->create()->slug,
        '{category}' => (string) Category::factory()->create()->id,
        '{customer}' => ($customer = Customer::factory()->create())->id,
        '{article}' => Article::factory()->create()->slug,
    ]);
    $form = json_decode(strtr((string) json_encode($form), ['{customer}' => $customer->id, '{category}' => (string) Category::query()->firstOrFail()->id]), true);
    assert(is_array($form) && is_string($form[$field]));
    // Writes a row like the one of the form, after the rules looked for it.
    $class::{$change ? 'updating' : 'creating'}(function (Model $model) use ($class, $field): void {
        assert(is_subclass_of($class, Model::class));
        $factory = Factory::factoryForModel($class);
        $class::withoutEvents(fn () => $factory->createOne([$field => $model->getAttribute($field)]));
    });

    $answer = json($method, $path, $form, tokenOf($user, '*'))->assertUnprocessable();
    $answer->assertSee('already');
})->with([
    'a team' => [Team::class, 'name', 'POST', '/api/teams', ['name' => 'Returns', 'settings' => []]],
    'the name of a team' => [Team::class, 'name', 'PATCH', '/api/teams/{team}', ['name' => 'Returns']],
    'a tag' => [Tag::class, 'name', 'POST', '/api/tags', ['name' => 'urgent', 'color' => '#ff8800']],
    'a category' => [Category::class, 'name', 'POST', '/api/categories', ['name' => 'Orders']],
    'the name of a category' => [Category::class, 'name', 'PATCH', '/api/categories/{category}', ['name' => 'Orders']],
    'a customer' => [Customer::class, 'email', 'POST', '/api/customers', ['name' => 'Kim Vale', 'email' => 'kim@example.com', 'plan' => 'free', 'address' => ['line1' => '2 High Street', 'city' => 'Riverton', 'postal_code' => '9876 ZX', 'country' => 'NL']]],
    'the address of a customer' => [Customer::class, 'email', 'PUT', '/api/customers/{customer}', ['name' => 'Kim Vale', 'email' => 'kim@example.com', 'plan' => 'free', 'address' => ['line1' => '2 High Street', 'city' => 'Riverton', 'postal_code' => '9876 ZX', 'country' => 'NL']]],
    'an invoice' => [Invoice::class, 'number', 'POST', '/api/invoices', ['customer_id' => '{customer}', 'number' => '2027-0001', 'currency' => 'EUR', 'issued_on' => '2026-12-01', 'due_on' => '2026-12-31', 'lines' => [['description' => 'Setup', 'quantity' => 1, 'unit_price' => '10.00']]]],
    'an article' => [Article::class, 'slug', 'POST', '/api/articles', ['title' => 'Cancel an order', 'slug' => 'cancel', 'category_id' => '{category}', 'body' => 'Open the order and choose Cancel.']],
    'an account' => [User::class, 'email', 'PATCH', '/api/profile', ['email' => 'kim@example.com', 'current_password' => 'password']],
]);

it('lends a device to one borrower at a time', function () {
    travelTo('2026-12-01 09:30:00');
    $loan = Loan::factory()->for(Device::factory()->create(['in_service' => false]))->create(['starts_on' => '2026-12-10', 'due_on' => '2026-12-20']);
    $send = fn (string $from, string $until, ?string $device = null) => postJson('/api/v2/loans', [
        'device_id' => $device ?? $loan->device_id, 'borrower' => 'Flower Shop', 'contact' => 'garden@example.com', 'courier_code' => 'VAN12', 'box_number' => '120045',
        'starts_on' => $from, 'due_on' => $until, 'insurance' => 240000, 'terms' => true, 'resale' => false, 'handling' => ['padded'],
    ], tokenOf(somebody(Role::Technician), 'loans'));

    foreach ([['2026-12-20', '2026-12-30'], ['2026-12-02', '2026-12-10'], ['2026-12-12', '2026-12-13'], ['2026-12-02', '2026-12-30']] as [$from, $until]) {
        $send($from, $until)->assertConflict()->assertJson(['message' => "The device is on loan to {$loan->borrower} until 2026-12-20."]);
    }
    $send('2026-12-21', '2026-12-30')->assertStatus(303);
    $send('2026-12-10', '2026-12-20', Device::factory()->create(['in_service' => false])->id)->assertStatus(303);
});

it('does not say to whom a device is lent, to a token that may not read loans', function () {
    $loan = Loan::factory()->create(['starts_on' => now()->subDay(), 'due_on' => now()->addDay()]);
    json('DELETE', "/api/v2/devices/{$loan->device_id}", [], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertConflict()->assertExactJson(['message' => 'The device is on loan, or will be soon.']);
});

it('holds a slot for whoever was first, who can hold it longer', function () {
    $path = '/api/v2/slots/'.Slot::factory()->create()->id.'/hold';
    $first = tokenOf(somebody(Role::Customer), 'bookings');
    $second = tokenOf(somebody(Role::Customer), 'bookings');
    $hold = function (array $token, int $minutes) use ($path) {
        app('auth')->forgetGuards();

        return postJson($path, ['minutes' => $minutes], $token);
    };

    $hold($first, 5)->assertAccepted();
    $hold($second, 5)->assertConflict();
    // Two a minute is the limit for everybody together.
    travel(1)->minutes();
    $hold($first, 15)->assertAccepted();
    // The first five minutes are over now, and the fifteen are not.
    travel(10)->minutes();
    $hold($second, 5)->assertConflict();
    travel(5)->minutes();
    $hold($second, 5)->assertAccepted();
});

it('moves a ticket once', function () {
    $first = Ticket::factory()->create(['status' => TicketStatus::Open]);
    $second = Ticket::query()->findOrFail($first->id);
    $first->moveTo(TicketStatus::Resolved, 'Done.');

    expect(fn () => $second->moveTo(TicketStatus::Pending))->toThrow(HttpException::class, "A ticket can't go from resolved to pending.")
        ->and($first->refresh()->status)->toBe(TicketStatus::Resolved);
});

it('opens no ticket for a customer who was deleted meanwhile', function () {
    $customer = Customer::factory()->create();
    $customer->delete();

    expect(fn () => app(OpenTicket::class)(['customer_id' => $customer->id, 'subject' => 'It broke', 'body' => 'Again.', 'priority' => 2, 'channel' => 'web']))
        ->toThrow(ModelNotFoundException::class)->and(Ticket::query()->count())->toBe(0);
});

it('adds somebody to a team once', function () {
    $team = Team::factory()->create();
    $user = somebody();
    // Somebody else adds them between the rules and the write.
    DB::listen(function (QueryExecuted $query) use ($team, $user): void {
        if (str_contains($query->sql, 'count(*)') && str_contains($query->sql, 'team_user') && ! DB::table('team_user')->where('user_id', $user->id)->exists()) {
            DB::table('team_user')->insert(['team_id' => $team->id, 'user_id' => $user->id, 'role' => 'agent', 'created_at' => now(), 'updated_at' => now()]);
        }
    });

    postJson("/api/teams/{$team->slug}/members", ['user_id' => $user->id, 'role' => 'agent'], tokenOf(somebody(admin: true), '*'))
        ->assertUnprocessable()->assertJsonPath('errors.user_id.0', 'This user is in the team already.');
    expect($team->members()->count())->toBe(1);
});

it('does not change a ticket that was finished meanwhile', function () {
    $ticket = Ticket::factory()->create(['status' => TicketStatus::Open, 'subject' => 'It broke']);
    Ticket::retrieved(fn () => DB::table('tickets')->where('id', $ticket->id)->update(['status' => 'closed']));

    patchJson("/api/tickets/{$ticket->id}", ['subject' => 'Something else'], tokenOf(somebody(Role::Supervisor), 'tickets:write'))->assertStatus(423);
    expect(DB::table('tickets')->value('subject'))->toBe('It broke');
});
