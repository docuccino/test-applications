<?php

declare(strict_types=1);

namespace App\Enums;

enum WorkOrderState: string
{
    case Waiting = 'waiting';
    case InProgress = 'in_progress';
    case Finished = 'finished';
    case Abandoned = 'abandoned';
}
