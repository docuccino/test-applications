<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * A part that the application needs to work.
 */
enum Component: string
{
    case Database = 'database';
    case Queue = 'queue';
    case Storage = 'storage';
}
