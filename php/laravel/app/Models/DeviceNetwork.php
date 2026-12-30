<?php

declare(strict_types=1);

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Model;

/**
 * How a device is connected. It has the key of the device, because a device has only one.
 *
 * @property string $device_id
 * @property string $address
 * @property list<string> $name_servers
 * @property int|null $vlan
 */
#[Fillable(['address', 'name_servers', 'vlan'])]
class DeviceNetwork extends Model
{
    public $incrementing = false;

    protected $primaryKey = 'device_id';

    protected $keyType = 'string';

    protected $attributes = ['name_servers' => '[]', 'vlan' => null];

    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return ['name_servers' => 'array', 'vlan' => 'integer'];
    }
}
