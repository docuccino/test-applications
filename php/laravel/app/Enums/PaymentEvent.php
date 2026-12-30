<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * What became of a payment, in the words of the payment provider.
 */
enum PaymentEvent: string
{
    case Succeeded = 'payment.succeeded';
    case Failed = 'payment.failed';
}
