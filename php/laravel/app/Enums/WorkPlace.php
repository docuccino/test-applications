<?php

declare(strict_types=1);

namespace App\Enums;

enum WorkPlace: string
{
    case InHouse = 'in_house';
    case SentAway = 'sent_away';
}
