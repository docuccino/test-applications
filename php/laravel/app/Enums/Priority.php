<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * The order of the queue. Higher goes first.
 */
enum Priority: int
{
    case Low = 1;
    case Normal = 2;
    case High = 3;
    case Urgent = 4;

    public function label(): string
    {
        return strtolower($this->name);
    }
}
