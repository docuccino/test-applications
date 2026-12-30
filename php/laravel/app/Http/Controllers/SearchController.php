<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Models\Article;
use App\Models\Customer;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Collection;

final class SearchController
{
    private const array TYPES = ['article', 'customer', 'ticket'];

    /**
     * Search at once in everything that the token may read. Articles are for everybody, so only the published ones are
     * found. A list of types or a limit that makes no sense is left out, because the search can do without.
     */
    public function show(#[CurrentUser] User $user, Request $request): JsonResponse
    {
        $request->validate(['q' => ['required', 'string', 'between:2,100']]);
        $text = $request->string('q')->toString();
        $limit = $request->integer('limit');
        $limit = $limit >= 1 && $limit <= 25 ? $limit : 10;

        $hits = [];
        foreach ($this->types($user, $request->query('types')) as $type) {
            $hits[$type] = $this->find($type, $text, $limit);
        }

        return response()->json($hits);
    }

    /**
     * @return array<string>
     */
    private function types(User $user, mixed $asked): array
    {
        $readable = array_filter(self::TYPES, fn (string $type) => $type === 'article' || $user->mayRead($type.'s'));
        if (! is_array($asked) || $asked === [] || ! array_all($asked, fn (mixed $type) => in_array($type, self::TYPES, true))) {
            return $readable;
        }
        $types = array_filter(self::TYPES, fn (string $type) => in_array($type, $asked, true));
        abort_if(array_diff($types, $readable) !== [], 403, 'This token may not search for all of these types.');

        return $types;
    }

    /**
     * @return Collection<int, array{type: string, id: int|string, title: string}>
     */
    private function find(string $type, string $text, int $limit): Collection
    {
        $like = '%'.$text.'%';
        $hit = fn (int|string $id, string $title) => ['type' => $type, 'id' => $id, 'title' => $title];

        return match ($type) {
            'article' => Article::query()->published()->whereLike('title', $like)->limit($limit)->get()
                ->toBase()->map(fn (Article $article) => $hit($article->slug, $article->title)),
            'customer' => Customer::query()->whereLike('name', $like)->limit($limit)->get()
                ->toBase()->map(fn (Customer $customer) => $hit($customer->id, $customer->name)),
            default => Ticket::query()->whereLike('subject', $like)->limit($limit)->get()
                ->toBase()->map(fn (Ticket $ticket) => $hit($ticket->id, $ticket->subject)),
        };
    }
}
