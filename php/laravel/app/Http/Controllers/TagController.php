<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreTagRequest;
use App\Http\Resources\TagResource;
use App\Models\Tag;
use App\Support\Taken;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Gate;
use Spatie\QueryBuilder\AllowedFilter;
use Spatie\QueryBuilder\QueryBuilder;

final class TagController
{
    /**
     * The tags by name. With `fields[tags]`, each one has only those fields.
     *
     * @return Collection<int, Tag>
     */
    public function index(Request $request): Collection
    {
        $fields = $request->query('fields');
        abort_if(is_array($fields) && array_diff(array_keys($fields), ['tags']) !== [], 400, 'Only the fields of tags can be chosen.');

        return QueryBuilder::for(Tag::class)
            ->allowedFields('id', 'name', 'color')
            ->allowedFilters(AllowedFilter::beginsWith('name'))
            ->allowedSorts('name')
            ->defaultSort('name')
            ->get();
    }

    public function store(StoreTagRequest $request): TagResource
    {

        /** @var array{name: string, color: string} $tag */
        $tag = $request->validated();

        return new TagResource(Taken::orWrite('name', fn () => Tag::query()->create($tag)));
    }

    public function destroy(Tag $tag): Response
    {
        Gate::authorize('delete', $tag);
        $tag->delete();

        return response()->noContent();
    }
}
