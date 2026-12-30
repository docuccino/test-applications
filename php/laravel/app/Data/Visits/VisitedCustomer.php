<?php

declare(strict_types=1);

namespace App\Data\Visits;

use Spatie\LaravelData\Attributes\MapInputName;
use Spatie\LaravelData\Data;

/**
 * What a technician needs to get there.
 */
final class VisitedCustomer extends Data
{
    public function __construct(
        public readonly string $id,
        public readonly string $name,
        public readonly ?string $phone,
        #[MapInputName('address_line1')]
        public readonly string $street,
        #[MapInputName('address_city')]
        public readonly string $city,
    ) {}
}
