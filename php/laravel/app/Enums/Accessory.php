<?php

declare(strict_types=1);

namespace App\Enums;

enum Accessory: string
{
    case Charger = 'charger';
    case Cable = 'cable';
    case Case = 'case';
    case Stand = 'stand';
}
