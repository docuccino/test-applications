<?php

declare(strict_types=1);

namespace Database\Factories;

use App\Enums\Role;
use App\Models\User;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<User>
 */
class UserFactory extends Factory
{
    public function definition(): array
    {
        return [
            'name' => fake()->name(),
            'email' => fake()->unique()->safeEmail(),
            'email_verified_at' => now(),
            'password' => 'password',
            'role' => Role::Agent,
            'is_admin' => false,
            'timezone' => 'UTC',
        ];
    }

    /**
     * Somebody who turned a second factor on.
     *
     * @param  list<string>  $recovery
     */
    public function withSecondFactor(string $secret = 'JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP', array $recovery = []): static
    {
        return $this->state(['two_factor' => [
            'secret' => $secret,
            'last_step' => 0,
            'recovery_codes' => array_map(fn (string $code) => hash('sha256', $code), $recovery),
        ]]);
    }
}
