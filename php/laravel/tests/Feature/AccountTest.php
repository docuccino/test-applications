<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\User;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Hash;
use Illuminate\Support\Facades\Storage;
use Laravel\Sanctum\Sanctum;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\get;
use function Pest\Laravel\getJson;
use function Pest\Laravel\json;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\post;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

/*
 * Each test here sends an attack. SECURITY.md names the classes that they belong to.
 */

it('does not let a token for something else take over the account', function () {
    $user = somebody();

    patchJson('/api/profile', ['name' => 'Mine'], tokenOf($user, 'tickets:write'))->assertForbidden();
    patchJson('/api/profile', ['email' => 'mine@example.com'], tokenOf($user, 'account'))->assertJsonValidationErrorFor('current_password');
    putJson('/api/profile/password', ['password' => 'a-longer-secret-1', 'password_confirmation' => 'a-longer-secret-1'], tokenOf($user, 'account'))
        ->assertJsonValidationErrorFor('current_password');
});

it('ends every token with a new password', function () {
    $user = somebody();
    $stolen = tokenOf($user, '*');

    putJson('/api/profile/password', [
        'current_password' => 'password', 'password' => 'a-longer-secret-1', 'password_confirmation' => 'a-longer-secret-1',
    ], tokenOf($user, 'account'))->assertNoContent();

    app('auth')->forgetGuards();
    getJson('/api/profile', $stolen)->assertUnauthorized();
});

it('writes nothing for a password that changed in the meantime', function (string $method, string $path, array $body) {
    $user = somebody();
    $token = tokenOf($user, 'account');
    // The password was checked by now, and nothing is written yet.
    $changed = false;
    DB::connection()->beforeStartingTransaction(function () use ($user, &$changed) {
        if ($changed) {
            return;
        }
        $changed = true;
        $user->tokens()->delete();
        $user->newQuery()->whereKey($user->id)->update(['password' => Hash::make('Of-the-owner-1')]);
    });

    json($method, $path, ['email' => $user->email, ...$body], $token)->assertConflict();

    $now = $user->fresh();
    expect(Hash::check('Of-the-owner-1', (string) $now?->password))->toBeTrue()
        ->and($now?->email)->toBe($user->email)
        ->and($user->tokens()->count())->toBe(0);
})->with([
    'a new token' => ['POST', '/api/tokens', ['password' => 'password', 'device' => 'phone'], 3],
    'another password' => ['PUT', '/api/profile/password', ['current_password' => 'password', 'password' => 'Of-the-thief-1', 'password_confirmation' => 'Of-the-thief-1']],
    'another email address' => ['PATCH', '/api/profile', ['current_password' => 'password', 'email' => 'thief@example.com']],
]);

it('stops somebody who guesses passwords', function (string $method, string $path, array $guess, int $limit) {
    Sanctum::actingAs(somebody(), ['*']);
    for ($i = 0; $i < $limit; $i++) {
        json($method, $path, $guess)->assertUnprocessable();
    }

    json($method, $path, $guess)->assertTooManyRequests();
})->with([
    'signing in' => ['POST', '/api/tokens', ['email' => 'a@example.com', 'password' => 'a guess', 'device' => 'phone'], 3],
    'another password' => ['PUT', '/api/profile/password', ['current_password' => 'a guess'], 10],
    'another email address' => ['PATCH', '/api/profile', ['email' => 'a@example.com', 'current_password' => 'a guess'], 10],
]);

it('ignores what a person may not set themselves', function () {
    $user = somebody();

    patchJson('/api/profile', ['role' => 'supervisor', 'admin' => true, 'is_admin' => true, 'suspended_at' => null, 'slack_id' => 'U1'], tokenOf($user, 'account'))
        ->assertOk()->assertJson(['role' => 'agent', 'admin' => false]);

    expect($user->refresh()->slack_id)->toBeNull();
});

it('does not find the token of somebody else', function () {
    $theirs = somebody()->createToken('phone')->accessToken;

    deleteJson("/api/tokens/{$theirs->id}", [], tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertNotFound();
});

it('refuses a token that is expired, and one of an account that is suspended', function () {
    $user = somebody();
    $expired = $user->createToken('phone', ['*'], now()->subMinute())->plainTextToken;
    getJson('/api/profile', ['Authorization' => "Bearer {$expired}"])
        ->assertUnauthorized()->assertHeader('WWW-Authenticate', 'Bearer error="invalid_token", scope="account"');

    $good = tokenOf($user, '*');
    $user->forceFill(['suspended_at' => now()])->save();
    app('auth')->forgetGuards();
    getJson('/api/profile', $good)->assertForbidden();
});

it('answers with JSON when nobody asked for it', function () {
    get('/api/profile')->assertUnauthorized()->assertJson(['message' => 'Unauthenticated.']);
    post('/api/tokens')->assertUnprocessable()->assertJsonValidationErrorFor('email');
    get('/api/nothing')->assertNotFound()->assertExactJson(['message' => 'Not Found']);
});

it('shows nothing of an account that nobody should see', function () {
    $user = User::factory()->create();
    $user->forceFill(['slack_id' => 'U123', 'avatar_path' => 'avatars/me.png'])->save();

    $body = (string) getJson('/api/profile', tokenOf($user, 'account'))->assertOk()->getContent();

    expect($body)->not->toContain('password', 'two_factor', 'U123', 'avatar', 'remember_token');
});

it('keeps one avatar for each user', function () {
    $disk = Storage::fake('public');
    Sanctum::actingAs(somebody(), ['account']);

    $picture = fn () => ['avatar' => UploadedFile::fake()->image('../../me.png')];
    postJson('/api/profile/avatar', $picture())->assertCreated();
    postJson('/api/profile/avatar', $picture())->assertCreated();

    expect($disk->allFiles())->toHaveCount(1)
        ->and($disk->allFiles()[0])->toMatch('#^avatars/\w+\.png$#');
});
