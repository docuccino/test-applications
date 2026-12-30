<?php

declare(strict_types=1);

namespace App\Data;

use Spatie\LaravelData\Data;

/**
 * Who to call back about a ticket.
 */
final class Contact extends Data
{
    public function __construct(public string $name, public string $phone, public ?string $email = null) {}
}
