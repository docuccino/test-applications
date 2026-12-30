<?php

declare(strict_types=1);

namespace App\Data;

use App\Enums\Scope;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;
use Spatie\LaravelData\Attributes\Validation\Between;
use Spatie\LaravelData\Attributes\Validation\Email;
use Spatie\LaravelData\Attributes\Validation\Max;
use Spatie\LaravelData\Data;

/**
 * What a device sends for a token of its own.
 */
final class SignInData extends Data
{
    /**
     * @param  list<string>|null  $scopes  without any, the token may do all that its owner may
     */
    public function __construct(
        #[Email, Max(255)]
        public string $email,
        #[\SensitiveParameter]
        public string $password,
        #[Max(60)]
        public string $device,
        public ?array $scopes,
        #[Between(1, 365)]
        public ?int $expires_in_days,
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
     * @return array<string, list<mixed>>
     */
    public static function rules(): array
    {
        return [
            'scopes' => ['nullable', 'list', 'max:'.count(Scope::cases())],
            'scopes.*' => ['required', 'distinct', Rule::enum(Scope::class)],
        ];
    }

    /**
     * @return array<string, string>
     */
    public static function attributes(): array
    {
        return ['device' => 'device name'];
    }
}
