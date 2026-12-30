<?php

declare(strict_types=1);

namespace App\Rules;

use App\Models\Team;
use Closure;
use Illuminate\Contracts\Validation\ValidationRule;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Support\Str;
use Illuminate\Translation\PotentiallyTranslatedString;

/**
 * The address of a team is made from its name. So "First line" is taken when there is a "first-line", and a name
 * without a letter or a digit has no address.
 */
final readonly class FreeTeamName implements ValidationRule
{
    public function __construct(private ?Team $but = null) {}

    /**
     * @param  Closure(string, ?string=): PotentiallyTranslatedString  $fail
     */
    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        $name = is_string($value) ? $value : '';
        $slug = Str::slug($name);
        if ($slug === '') {
            $fail('The :attribute must have a letter or a digit.');

            return;
        }
        $same = Team::query()
            ->whereKeyNot($this->but?->id)
            ->where(fn (Builder $teams) => $teams
                ->whereRaw('lower(name) = ?', [mb_strtolower($name)])
                ->when($slug !== $this->but?->slug, fn (Builder $teams) => $teams->orWhere('slug', $slug)));
        if ($same->exists()) {
            $fail('validation.unique')->translate();
        }
    }
}
