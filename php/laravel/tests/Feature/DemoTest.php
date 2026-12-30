<?php

declare(strict_types=1);

use App\Models\User;
use Database\Seeders\DatabaseSeeder;

use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\seed;

it('has the accounts of the README', function (string $email) {
    seed(DatabaseSeeder::class);

    postJson('/api/tokens', ['email' => $email, 'password' => 'password', 'device' => 'laptop'])->assertCreated();
    getJson('/api/tickets', tokenOf(User::query()->where('email', 'agent@example.com')->firstOrFail(), 'tickets:read'))
        ->assertJsonPath('total', 3)->assertJsonPath('data.0.reference', 'HD-000001');
    getJson('/api/articles')->assertJsonPath('data.0.slug', 'restart-your-router');
})->with(['admin@example.com', 'agent@example.com', 'billing@example.com', 'technician@example.com', 'customer@example.com']);
