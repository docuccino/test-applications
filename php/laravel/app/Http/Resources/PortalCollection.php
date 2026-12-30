<?php

declare(strict_types=1);

namespace App\Http\Resources;

use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\ResourceCollection;
use Illuminate\Support\Arr;

/**
 * A page of a list, with the pages beside `data` as Laravel's own paginators have them. A collection of resources puts
 * them under `links` and `meta`, and clients should not have to read two kinds of pages.
 */
abstract class PortalCollection extends ResourceCollection
{
    /**
     * @param  array<string, mixed>  $paginated
     * @param  array<string, mixed>  $default
     * @return array<array-key, mixed>
     */
    public function paginationInformation(Request $request, array $paginated, array $default): array
    {
        return Arr::except($paginated, 'data');
    }
}
