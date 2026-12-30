<?php

declare(strict_types=1);

namespace App\Data;

use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;
use Spatie\LaravelData\Data;
use Spatie\LaravelData\Optional;

/**
 * What a user changes about themselves. What is not sent stays as it is.
 */
final class ProfileChange extends Data
{
    public function __construct(
        public string|Optional $name,
        public string|Optional $email,
        public string|Optional $timezone,
        public Preferences|Optional|null $preferences,
        #[\SensitiveParameter]
        public string|Optional|null $current_password,
    ) {}

    /**
     * @param  array<string, mixed>  $properties
     * @return array<string, mixed>
     */
    public static function prepareForPipeline(array $properties): array
    {
        if (is_string($properties['email'] ?? null)) {
            $properties['email'] = Str::lower($properties['email']);
        }

        return $properties;
    }

    /**
     * Another email address needs the password. Whoever has the address can reset
     * the password, so a token alone must not change it.
     *
     * @return array<string, list<mixed>>
     */
    public static function rules(#[CurrentUser] User $user): array
    {
        $email = request()->input('email');
        $moves = is_string($email) && Str::lower($email) !== $user->email;

        return [
            'name' => ['sometimes', 'required', 'string', 'between:2,255'],
            'email' => ['sometimes', 'required', 'string', 'email', 'max:255', Rule::unique(User::class)->ignore($user)],
            'timezone' => ['sometimes', 'required', 'string', 'timezone'],
            'current_password' => $moves ? ['required', 'string', 'current_password:sanctum'] : ['exclude'],
        ];
    }
}
