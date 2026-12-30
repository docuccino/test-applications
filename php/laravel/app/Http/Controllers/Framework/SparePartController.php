<?php

declare(strict_types=1);

namespace App\Http\Controllers\Framework;

use App\Http\Requests\StoreSparePartRequest;
use App\Models\SparePart;
use App\Models\User;
use App\Support\StoredFiles;
use App\Support\Taken;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;
use Symfony\Component\HttpFoundation\StreamedResponse;

final class SparePartController
{
    /**
     * @return Collection<int, SparePart>
     */
    public function index(): Collection
    {
        return SparePart::query()->orderBy('number')->limit(200)->get();
    }

    /**
     * What we pay for it, and to whom, is only for administrators.
     */
    public function show(#[CurrentUser] User $user, SparePart $part): SparePart
    {
        return $user->is_admin ? $part->makeVisible(['purchase_price', 'ordered_from']) : $part;
    }

    /**
     * It may have a drawing, so it can come as a form.
     */
    public function store(StoreSparePartRequest $request): SparePart
    {
        $drawing = $request->file('drawing')?->store('drawings', 'local');
        abort_if($drawing === false, 500);

        return StoredFiles::orUndo('local', array_filter([$drawing]), fn () => Taken::orWrite('number', function () use ($request, $drawing) {
            /** @var array<string, mixed> $fields */
            $fields = $request->safe()->except('drawing');
            $part = new SparePart($fields);
            $part->drawing = $drawing;
            $part->save();

            return $part;
        }));
    }

    /**
     * More of them came in.
     */
    public function deliver(Request $request, SparePart $part): SparePart
    {
        $request->validate(['quantity' => ['required', Rule::numeric()->integer(strict: true)->between(1, 1000)]]);
        // The database adds, so that two deliveries at once both count.
        $part->increment('stock', $request->integer('quantity'));

        return $part->refresh();
    }

    public function drawing(SparePart $part): StreamedResponse
    {
        abort_if($part->drawing === null, 404, 'This part has no drawing.');

        return Storage::disk('local')->download($part->drawing, "{$part->number}.pdf");
    }
}
