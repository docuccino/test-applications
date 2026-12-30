<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * How a question came in.
 */
enum Channel: string
{
    case Email = 'email';
    case Phone = 'phone';
    case Web = 'web';
}
