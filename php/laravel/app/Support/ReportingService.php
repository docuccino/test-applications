<?php

declare(strict_types=1);

namespace App\Support;

use Carbon\CarbonInterval;
use Illuminate\Support\Sleep;

/**
 * Stands in for the service that makes the reports. It always says the same, and takes as long as the settings say, so
 * that an answer can be late.
 */
final class ReportingService
{
    private const int EXPECTED = 1200;

    /**
     * How many places will be sold, or null when that takes longer than somebody wants to wait.
     */
    public function expected(int $milliseconds): ?int
    {
        $delay = (int) CarbonInterval::fromString(config()->string('helpdesk.report_delay'))->totalMilliseconds;
        Sleep::for(min($delay, $milliseconds))->milliseconds();

        return $delay <= $milliseconds ? self::EXPECTED : null;
    }
}
