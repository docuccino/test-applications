<?php

declare(strict_types=1);

namespace App\Webhooks;

use GuzzleHttp\Exception\ConnectException;
use GuzzleHttp\Promise\PromiseInterface;
use GuzzleHttp\Psr7\FnStream;
use GuzzleHttp\Psr7\Utils as Psr7;
use GuzzleHttp\Utils;
use Psr\Http\Message\RequestInterface;
use Symfony\Component\HttpFoundation\IpUtils;

/**
 * The last step of sending a request: it connects to public addresses only.
 *
 * It looks up where the name leads, and has curl connect to just that address. So the name cannot lead to a private
 * one a moment later.
 */
final readonly class PublicAddress
{
    /** What is not on the internet, or reaches a private address by another name. */
    private const array NOT_PUBLIC = [
        '0.0.0.0/8', '10.0.0.0/8', '100.64.0.0/10', '127.0.0.0/8', '169.254.0.0/16', '172.16.0.0/12', '192.0.0.0/24',
        '192.88.99.0/24', '192.168.0.0/16', '198.18.0.0/15', '224.0.0.0/3',
        '2001::/23', '2002::/16',
    ];

    /**
     * @param  array<string, mixed>  $options
     */
    public function __invoke(RequestInterface $request, array $options): PromiseInterface
    {
        $address = array_find(self::addressesOf(trim($request->getUri()->getHost(), '[]')), self::is(...))
            ?? throw new ConnectException('The address is not on the public internet.', $request);
        $curl = $options['curl'] ?? [];
        $options['curl'] = [CURLOPT_CONNECT_TO => ['::'.(str_contains($address, ':') ? "[{$address}]" : $address).':']] + (is_array($curl) ? $curl : []);
        // Only the status matters to us, and the other application could send without end.
        $options['sink'] = FnStream::decorate(Psr7::streamFor(), ['write' => strlen(...)]);
        // A proxy would look the name up again.
        $options['proxy'] = '';

        return Utils::chooseHandler()($request, $options);
    }

    public static function is(string $address): bool
    {
        return IpUtils::checkIp($address, ['0.0.0.0/0', '2000::/3']) && ! IpUtils::checkIp($address, self::NOT_PUBLIC);
    }

    /**
     * @return list<string>
     */
    private static function addressesOf(string $host): array
    {
        if (filter_var($host, FILTER_VALIDATE_IP) !== false) {
            return [$host];
        }

        return [
            ...gethostbynamel($host) ?: [],
            ...array_filter(array_column(dns_get_record($host, DNS_AAAA) ?: [], 'ipv6'), is_string(...)),
        ];
    }
}
