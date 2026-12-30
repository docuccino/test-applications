<?php

declare(strict_types=1);

namespace App\Enums;

enum InvoiceStatus: string
{
    case Draft = 'draft';
    case Sent = 'sent';
    /** Its card is being charged. */
    case Paying = 'paying';
    case Paid = 'paid';
    case Void = 'void';
}
