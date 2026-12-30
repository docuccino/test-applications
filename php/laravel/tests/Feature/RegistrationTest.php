<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Auth\Notifications\VerifyEmail;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Facades\Notification;
use Symfony\Component\Mailer\Exception\TransportException;

use function Pest\Laravel\postJson;

/**
 * @param  array<string, mixed>  $fields
 * @return array<string, mixed>
 */
function aRegistration(array $fields = []): array
{
    return ['name' => 'New Member', 'email' => 'new@example.com', 'password' => 'Correct-Horse-9', 'handle' => 'newby', 'born_on' => '1990-05-17', 'plan' => 'personal', ...$fields];
}

it('makes a customer, whatever else the form says', function () {
    Notification::fake();
    postJson('/api/v2/registrations', aRegistration([
        'role' => 'supervisor', 'is_admin' => true, 'admin' => true, 'id' => 99, 'email_verified_at' => '2026-01-01', 'timezone' => 'nowhere',
    ]))->assertCreated()->assertJsonPath('role', 'customer');

    $user = User::query()->firstWhere('email', 'new@example.com');
    expect($user?->role)->toBe(Role::Customer)
        ->and($user?->is_admin)->toBeFalse()
        ->and($user?->email_verified_at)->toBeNull()
        ->and($user?->id)->not->toBe(99)
        ->and($user?->timezone)->toBe('UTC')
        ->and($user?->password)->not->toBe('Correct-Horse-9');
    Notification::assertSentTo([$user], VerifyEmail::class);
});

it('keeps the account when the mail cannot be sent', function () {
    Mail::shouldReceive('mailer')->andThrow(new TransportException('The mail server is down.'));

    postJson('/api/v2/registrations', aRegistration())->assertCreated();
    expect(User::query()->where('email', 'new@example.com')->exists())->toBeTrue();
});

it('answers as the form does when somebody else was quicker with the address', function () {
    User::creating(function (User $user): void {
        User::flushEventListeners();
        User::factory()->create(['email' => $user->email]);
    });

    postJson('/api/v2/registrations', aRegistration())->assertJsonValidationErrorFor('email');
});

it('takes nothing that would be a 500', function (array $fields, string $wrong) {
    /** @var array<string, mixed> $fields */
    postJson('/api/v2/registrations', aRegistration($fields))->assertJsonValidationErrorFor($wrong);
})->with([
    [['name' => ['a']], 'name'], [['password' => ['a']], 'password'], [['handle' => ['admin']], 'handle'], [['handle' => 'ADMIN'], 'handle'],
    [['handle' => 'аdmin'], 'handle'], [['born_on' => ['1990-05-17']], 'born_on'], [['born_on' => 'yesterday'], 'born_on'], [['plan' => ['shared']], 'plan'],
    [['plan' => 'shared', 'colleague' => ['a']], 'colleague'], [['interests' => 'phones'], 'interests'], [['interests' => [['a']]], 'interests.0'],
    [['interests' => ['a' => 'phones']], 'interests'], [['password' => 'Horse-9'.str_repeat('é', 33)], 'password'], [['email' => ['a@example.com']], 'email'],
]);
