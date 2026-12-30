<?php

declare(strict_types=1);

namespace App\Enums;

enum VisitResult: string
{
    case Done = 'done';
    case Missed = 'missed';
}
