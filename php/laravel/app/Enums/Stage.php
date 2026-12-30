<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * How far a course has come. It is stored as a number, so that "announced or later" is one comparison, and read as a word.
 */
enum Stage: int
{
    case Draft = 0;
    case Announced = 1;
    case Open = 2;
    case Closed = 3;

    public function label(): string
    {
        return strtolower($this->name);
    }

    public static function fromLabel(string $label): ?self
    {
        return array_find(self::cases(), fn (self $stage) => $stage->label() === $label);
    }
}
