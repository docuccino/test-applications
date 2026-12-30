<?php

declare(strict_types=1);

namespace App\Data;

use Spatie\LaravelData\Data;

/**
 * What a user picks for themselves. It is a JSON column of `users`.
 */
final class Preferences extends Data
{
    /**
     * @param  list<string>  $shortcuts
     */
    public function __construct(
        public string $theme = '',
        public bool $notifications = false,
        public array $shortcuts = [],
    ) {}

    /**
     * @return array<string, list<string>>
     */
    public static function rules(): array
    {
        return [
            'theme' => ['string', 'max:40'],
            'notifications' => ['boolean'],
            'shortcuts' => ['list', 'max:50'],
            'shortcuts.*' => ['string', 'max:40'],
        ];
    }
}
