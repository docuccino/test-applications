<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Data\Visits\OnSite;
use App\Data\Visits\Place;
use App\Data\Visits\Remote;
use App\Models\User;
use App\Models\Visit;
use Carbon\CarbonImmutable;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Response;

/**
 * The visits of a technician, for the calendar on their phone.
 */
final class CalendarController
{
    public function __invoke(#[CurrentUser('web')] User $technician): Response
    {
        $visits = Visit::query()
            ->with('customer')
            ->where('technician_id', $technician->id)
            ->where('ends_at', '>', now()->subMonth())
            ->orderBy('starts_at')
            ->limit(500)
            ->get();
        $lines = ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//Helpdesk//Visits//EN'];
        foreach ($visits as $visit) {
            $place = Place::from($visit->place);
            array_push(
                $lines,
                'BEGIN:VEVENT',
                "UID:{$visit->id}",
                'DTSTAMP:'.self::time($visit->updated_at),
                'DTSTART:'.self::time($visit->starts_at),
                'DTEND:'.self::time($visit->ends_at),
                'SUMMARY:'.self::text("Visit to {$visit->customer->name}"),
                'LOCATION:'.self::text(match (true) {
                    $place instanceof OnSite => "{$visit->customer->address_line1}, {$visit->customer->address_city}, {$place->room}",
                    $place instanceof Remote => $place->link,
                    default => '',
                }),
                'END:VEVENT',
            );
        }
        $lines[] = 'END:VCALENDAR';

        return response(implode("\r\n", array_map(self::fold(...), $lines))."\r\n")->header('Content-Type', 'text/calendar; charset=utf-8');
    }

    private static function time(CarbonImmutable $time): string
    {
        return $time->utc()->format('Ymd\THis\Z');
    }

    /**
     * A name with a line break in it would write lines of its own.
     */
    private static function text(string $text): string
    {
        return strtr($text, ['\\' => '\\\\', ';' => '\\;', ',' => '\\,', "\r\n" => '\\n', "\n" => '\\n', "\r" => '\\n']);
    }

    /**
     * A line has at most 75 bytes, and goes on behind a space.
     */
    private static function fold(string $line): string
    {
        $parts = [];
        while (strlen($line) > 74) {
            $parts[] = $part = mb_strcut($line, 0, 74, 'UTF-8');
            $line = substr($line, strlen($part));
        }

        return implode("\r\n ", [...$parts, $line]);
    }
}
