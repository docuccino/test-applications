<?php

declare(strict_types=1);

namespace App\Data;

use Laravel\Sanctum\NewAccessToken;
use Spatie\LaravelData\Data;

/**
 * The only answer that has the token itself in it.
 */
final class NewTokenData extends Data
{
    public function __construct(
        public string $token,
        public string $token_type,
        public TokenData $details,
        public UserData $user,
    ) {}

    public static function of(NewAccessToken $token, UserData $user): self
    {
        return new self($token->plainTextToken, 'Bearer', TokenData::from($token->accessToken), $user);
    }
}
