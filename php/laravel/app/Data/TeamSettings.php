<?php

declare(strict_types=1);

namespace App\Data;

use App\Data\Transformers\MapTransformer;
use Spatie\LaravelData\Attributes\WithTransformer;
use Spatie\LaravelData\Data;

/**
 * How a team picks up its work. It is a JSON column of `teams`.
 */
final class TeamSettings extends Data
{
    /**
     * @param  array<string, string>  $signature_for  a signature for each channel
     */
    public function __construct(
        public bool $auto_assign = false,
        public int $max_open = 0,
        #[WithTransformer(MapTransformer::class)]
        public array $signature_for = [],
    ) {}
}
