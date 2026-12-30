<?php

declare(strict_types=1);

namespace App\Http\Resources;

final class DeviceCardCollection extends PortalCollection
{
    public $collects = DeviceCardResource::class;
}
