<?php

declare(strict_types=1);

namespace App\Billing;

use Symfony\Component\HttpKernel\Exception\HttpException;

/**
 * There was no answer, so the money may be gone. Only the same key can find out.
 */
final class GatewayUnreachable extends HttpException
{
    public function __construct()
    {
        parent::__construct(503, 'Payments are down for a moment. Ask again with the same key.', headers: ['Retry-After' => '30']);
    }
}
