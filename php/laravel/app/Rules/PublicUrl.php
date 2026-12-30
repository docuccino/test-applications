<?php

declare(strict_types=1);

namespace App\Rules;

use App\Webhooks\PublicAddress;
use Closure;
use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Support\Str;
use Illuminate\Translation\PotentiallyTranslatedString;

/**
 * Refuses links to this machine and to private networks. A name can lead somewhere else later, so
 * PublicAddress looks again when we connect.
 */
final class PublicUrl implements ValidationRule
{
    /**
     * @param  Closure(string, ?string=): PotentiallyTranslatedString  $fail
     */
    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        $host = parse_url(is_string($value) ? $value : '', PHP_URL_HOST);
        $host = Str::lower(trim(is_string($host) ? rtrim($host, '.') : '', '[]'));
        $private = filter_var($host, FILTER_VALIDATE_IP) === false
            ? ! str_contains($host, '.') || Str::endsWith($host, ['.localhost', '.internal', '.local'])
            : ! PublicAddress::is($host);
        if ($private) {
            $fail('The :attribute must be an address on the public internet.');
        }
    }
}
