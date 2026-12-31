<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Resources\MakerResource;
use App\Models\Maker;
use Illuminate\Http\Request;
use Illuminate\Pagination\LengthAwarePaginator;

/**
 * Finds makers by a part of their name or website, with Laravel Scout.
 */
final class MakerSearchController
{
    /**
     * @return LengthAwarePaginator<int, MakerResource>
     */
    public function __invoke(Request $request): LengthAwarePaginator
    {
        $request->validate(['q' => ['required', 'string', 'between:2,100'], 'country' => ['sometimes', 'string', 'size:2']]);

        $makers = Maker::search($request->string('q')->toString())
            ->when($request->filled('country'), fn ($search) => $search->where('country', $request->string('country')->upper()->toString()))
            ->orderBy('id')
            ->paginate(10);
        /** @var LengthAwarePaginator<int, Maker> $makers */

        return $makers->withQueryString()->through(fn (Maker $maker) => new MakerResource($maker));
    }
}
