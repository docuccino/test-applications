<?php

declare(strict_types=1);

namespace App\Data;

use App\Rules\FitsTheHash;
use Illuminate\Validation\Rules\Password;
use Spatie\LaravelData\Data;

final class PasswordChange extends Data
{
    public function __construct(
        #[\SensitiveParameter]
        public string $current_password,
        #[\SensitiveParameter]
        public string $password,
    ) {}

    /**
     * @return array<string, list<mixed>>
     */
    public static function rules(): array
    {
        return [
            'current_password' => ['required', 'string', 'current_password:sanctum'],
            'password' => ['required', 'string', Password::min(10)->letters()->numbers(), new FitsTheHash, 'confirmed', 'different:current_password'],
        ];
    }
}
