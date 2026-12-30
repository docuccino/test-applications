<?php

declare(strict_types=1);

namespace App\Enums;

enum DeviceKind: string
{
    case Router = 'router';
    case Printer = 'printer';
    case Phone = 'phone';
    case Monitor = 'monitor';

    /**
     * Whether these come in batches, and each has a number in its own.
     */
    public function isNumbered(): bool
    {
        return $this === self::Phone || $this === self::Monitor;
    }
}
