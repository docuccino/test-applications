<?php

declare(strict_types=1);

namespace App\Http\Resources\JsonApi;

use App\Models\Storeroom;
use Illuminate\Http\Resources\JsonApi\JsonApiResource;

/**
 * @mixin Storeroom
 */
final class StoreroomResource extends JsonApiResource
{
    /** @var list<string> */
    public array $attributes = ['name', 'floor'];
}
