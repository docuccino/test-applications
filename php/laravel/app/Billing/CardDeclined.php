<?php

declare(strict_types=1);

namespace App\Billing;

use Symfony\Component\HttpKernel\Exception\HttpException;

final class CardDeclined extends HttpException
{
    public function __construct(string $reason)
    {
        parent::__construct(402, "The card was declined: {$reason}");
    }
}
