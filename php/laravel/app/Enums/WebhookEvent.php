<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * What another application can listen for.
 */
enum WebhookEvent: string
{
    case TicketCreated = 'ticket.created';
    case TicketResolved = 'ticket.resolved';
    case InvoicePaid = 'invoice.paid';
}
