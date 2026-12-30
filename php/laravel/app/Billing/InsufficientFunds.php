<?php

declare(strict_types=1);

namespace App\Billing;

use Symfony\Component\HttpKernel\Exception\HttpException;

final class InsufficientFunds extends HttpException
{
    public function __construct(public readonly int $balance, int $amount)
    {
        $short = $amount - $balance;
        parent::__construct(402, "The credit holds {$balance} cents, which is {$short} short.");
    }
}
