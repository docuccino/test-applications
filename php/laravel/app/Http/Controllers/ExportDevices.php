<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Device;
use App\Support\Csv;
use Illuminate\Http\Request;
use Illuminate\Support\LazyCollection;
use Symfony\Component\HttpFoundation\StreamedJsonResponse;
use Symfony\Component\HttpFoundation\StreamedResponse;

/**
 * Every device, row by row: as an object of JSON, or as CSV for a spreadsheet.
 */
final class ExportDevices
{
    private const array UNBUFFERED = ['X-Accel-Buffering' => 'no'];

    public function __invoke(Request $request): StreamedResponse
    {
        $devices = Device::query()->orderBy('serial_number')->lazy(500);

        return $request->prefers(['application/json', 'text/csv']) === 'text/csv'
            ? response()->streamDownload(fn () => $this->write($devices), 'devices.csv', ['Content-Type' => 'text/csv; charset=utf-8', ...self::UNBUFFERED])
            : new StreamedJsonResponse(['devices' => $devices->map($this->line(...))], 200, self::UNBUFFERED);
    }

    /**
     * @return array{serial: string, name: string, colours?: list<string>}
     */
    private function line(Device $device): array
    {
        return [
            'serial' => $device->serial_number,
            'name' => $device->name,
            ...$device->colors === [] ? [] : ['colours' => $device->colors],
        ];
    }

    /**
     * @param  LazyCollection<int, Device>  $devices
     */
    private function write(LazyCollection $devices): void
    {
        Csv::write(['serial', 'name', 'value']);
        foreach ($devices as $device) {
            Csv::write([$device->serial_number, $device->name, $device->replacement_value]);
        }
    }
}
