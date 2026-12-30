<?php

declare(strict_types=1);

namespace App\Data;

use Carbon\CarbonImmutable;
use Laravel\Sanctum\PersonalAccessToken;
use Spatie\LaravelData\Data;

/**
 * A token of the signed-in user, without the secret in it.
 */
final class TokenData extends Data
{
    /**
     * @param  list<string>  $scopes  `*` is all of them
     */
    public function __construct(
        public int $id,
        public string $name,
        public array $scopes,
        public ?CarbonImmutable $last_used_at,
        public ?CarbonImmutable $expires_at,
        public ?CarbonImmutable $created_at,
    ) {}

    public static function fromModel(PersonalAccessToken $token): self
    {
        return new self(
            id: $token->id,
            name: $token->name,
            scopes: array_values(array_filter($token->abilities ?? [], is_string(...))),
            last_used_at: $token->last_used_at?->toImmutable(),
            expires_at: $token->expires_at?->toImmutable(),
            created_at: $token->created_at?->toImmutable(),
        );
    }
}
