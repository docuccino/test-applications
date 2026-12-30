<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * What a token may be allowed to do. Each route names the scope that it needs.
 */
enum Scope: string
{
    case Account = 'account';
    case TicketsRead = 'tickets:read';
    case TicketsWrite = 'tickets:write';
    case CustomersRead = 'customers:read';
    case CustomersWrite = 'customers:write';
    case TeamsRead = 'teams:read';
    case TeamsWrite = 'teams:write';
    case ArticlesWrite = 'articles:write';
    case BillingRead = 'billing:read';
    case BillingWrite = 'billing:write';
    case DevicesRead = 'devices:read';
    case DevicesWrite = 'devices:write';
    case Loans = 'loans';
    case Bookings = 'bookings';
    case Questions = 'questions';
    case WebhooksManage = 'webhooks:manage';
    case Admin = 'admin';

    /**
     * What a token must have, one of them, to read a kind of thing. A token that may write it may read it too.
     *
     * @return non-empty-list<self>
     */
    public static function toRead(string $kind): array
    {
        return [self::from($kind.':read'), self::from($kind.':write')];
    }
}
