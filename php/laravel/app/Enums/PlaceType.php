<?php

declare(strict_types=1);

namespace App\Enums;

enum PlaceType: string
{
    case OnSite = 'on_site';
    case Remote = 'remote';
}
