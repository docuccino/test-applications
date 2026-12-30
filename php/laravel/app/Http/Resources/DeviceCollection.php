<?php

declare(strict_types=1);

namespace App\Http\Resources;

final class DeviceCollection extends PortalCollection
{
    public $collects = DeviceResource::class;
}
