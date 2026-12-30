<?php

declare(strict_types=1);

namespace App\Enums;

enum TicketStatus: string
{
    case Open = 'open';
    case Pending = 'pending';
    case Resolved = 'resolved';
    case Closed = 'closed';

    public function canBecome(self $next): bool
    {
        return in_array($next, match ($this) {
            self::Open => [self::Pending, self::Resolved, self::Closed],
            self::Pending => [self::Open, self::Resolved],
            self::Resolved => [self::Open, self::Closed],
            self::Closed => [],
        }, true);
    }

    /**
     * @return list<self> what somebody still has to work on
     */
    public static function unfinished(): array
    {
        return [self::Open, self::Pending];
    }

    public function isFinished(): bool
    {
        return $this === self::Resolved || $this === self::Closed;
    }
}
