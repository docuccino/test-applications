<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Slot;
use App\Models\Storeroom;
use Generator;
use Illuminate\Http\Request;
use Illuminate\Http\StreamedEvent;
use RuntimeException;
use Symfony\Component\HttpFoundation\StreamedResponse;

/**
 * Pushes what happens in the building to screens and apps.
 */
final class LiveController
{
    /**
     * How full each slot is, from the event that the client saw last. The streams of Laravel have no ids, which a client
     * needs to go on where it stopped. So this one is written by hand.
     */
    public function slots(Request $request): StreamedResponse
    {
        $slots = Slot::query()->announced()
            ->withSum('bookings as taken', 'seats')
            ->where('id', '>', (int) $request->header('Last-Event-ID'))
            ->orderBy('id')
            ->get();

        return response()->stream(function () use ($slots): Generator {
            foreach ($slots as $slot) {
                $data = ['slot_id' => $slot->id, 'taken' => (int) $slot->taken, 'free' => $slot->capacity - (int) $slot->taken];
                yield "event: occupancy\ndata: ".json_encode($data, JSON_THROW_ON_ERROR)."\nid: {$slot->id}\n\n";
            }
            yield 'event: done'."\ndata: ".json_encode(['sent' => $slots->count()], JSON_THROW_ON_ERROR)."\n\n";
        }, 200, ['Content-Type' => 'text/event-stream', 'Cache-Control' => 'no-cache', 'X-Accel-Buffering' => 'no']);
    }

    public function announcements(): StreamedResponse
    {
        return response()->eventStream(function (): Generator {
            yield __('The phones close at 17:00.');
            yield ['at' => now(), 'line' => 2];
        });
    }

    /**
     * What the sensor of a storeroom measures. The stream breaks off when the sensor does.
     */
    public function climate(Storeroom $storeroom): StreamedResponse
    {
        return response()->eventStream(function () use ($storeroom): Generator {
            yield new StreamedEvent('climate', ['temperature' => $storeroom->climate_temperature, 'humidity' => $storeroom->climate_humidity]);
            throw_if($storeroom->sensor_address === null, RuntimeException::class, 'The sensor hung up.');
        }, endStreamWith: null);
    }
}
