<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * What a customer pays for.
 */
enum Plan: string
{
    case Free = 'free';
    case Standard = 'standard';
    case Premium = 'premium';

    /**
     * Whether it has all that another one has. Each plan has more than the one before.
     */
    public function includes(self $other): bool
    {
        return array_search($this, self::cases(), true) >= array_search($other, self::cases(), true);
    }
}
