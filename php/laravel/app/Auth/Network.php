<?php

declare(strict_types=1);

namespace App\Auth;

use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\IpUtils;

/**
 * Who a limit for guests is for. With IPv6 one customer of a provider has a whole network of addresses, and could take
 * another one for each guess. So the network counts there, and with IPv4 the address.
 */
final class Network
{
    public static function of(Request $request): string
    {
        return IpUtils::anonymize((string) $request->ip(), v4Bytes: 0);
    }
}
