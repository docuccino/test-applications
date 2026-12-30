<?php

declare(strict_types=1);

namespace App\Billing;

use Symfony\Component\HttpKernel\Exception\HttpException;

/**
 * What the company said that issued the credit. With a time, it may be asked again later.
 */
final class IssuerRefused extends HttpException
{
    public function __construct(string $code, ?int $seconds = null)
    {
        $headers = ['X-Refusal-Code' => $code] + ($seconds === null ? [] : ['Retry-After' => (string) $seconds]);
        parent::__construct($seconds === null ? 422 : 429, "The issuer refused with code {$code}.", headers: $headers);
    }
}
