<?php

declare(strict_types=1);

namespace App\Http\Resources;

use Illuminate\Http\Resources\Attributes\Collects;
use Illuminate\Http\Resources\Attributes\PreserveKeys;
use Illuminate\Http\Resources\Json\ResourceCollection;

/**
 * Makers for a client that looks each of them up by its id. They are an object with the ids as its keys, and no list.
 */
#[Collects(MakerRowResource::class)]
#[PreserveKeys]
final class MakerLookup extends ResourceCollection
{
    /** Without a name around them, Laravel counts the keys from 0 again. */
    public static $wrap = 'makers';
}
