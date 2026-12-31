<?php

declare(strict_types=1);

use Illuminate\Support\Arr;
use Illuminate\Support\Facades\Lang;
use Tests\Evidence\Player;
use Tests\Evidence\Recording;
use Tests\Evidence\Reference;
use Tests\TestCase;

/**
 * What an answer says to people.
 *
 * @return list<string>
 */
function said(stdClass $answer): array
{
    if (! $answer->Body instanceof stdClass) {
        return [];
    }
    $texts = [$answer->Body->message ?? null, ...Arr::flatten((array) json_decode((string) json_encode($answer->Body->errors ?? []), true))];

    return array_values(array_filter($texts, is_string(...)));
}

/**
 * The fields that a message names in English. One such as findings.0.area stays as it was sent.
 *
 * @return list<string>
 */
function unnamed(stdClass $answer): array
{
    $fields = [];
    foreach ((array) data_get($answer, 'Body.errors') as $field => $messages) {
        $name = str_replace('_', ' ', (string) $field);
        if (! str_contains($name, '.') && ! Lang::has("validation.attributes.{$field}", 'nl', false) && str_contains((string) json_encode($messages), " {$name} ")) {
            $fields[] = "The field {$name}.";
        }
    }

    return $fields;
}

function spoken(stdClass $answer): ?string
{
    $language = data_get($answer, 'Headers.Content-Language');

    return is_string($language) ? $language : null;
}

// It sends every request to the portal once more, by somebody who reads Dutch.
it('says in Dutch what it says in English', function (string $run) {
    /** @var TestCase $this */
    $player = new Player($this, $run);
    $english = Recording::of($run);
    $same = [];
    foreach (Reference::playable($run) as $i => $entry) {
        $dutch = $player->play($entry->inDutch());
        if (spoken($dutch) === 'nl' && spoken($english[$i]) === 'en') {
            array_push($same, ...array_intersect(said($dutch), said($english[$i])), ...unnamed($dutch));
        }
    }

    expect(array_values(array_unique($same)))->toBe([], 'These have no Dutch in lang/, or the code does not translate them.');
})->with(fn () => array_keys(array_filter(Reference::runs(), fn (array $entries) => array_any($entries, fn ($entry) => str_starts_with($entry->path, '/api/v2/')))));

it('has enough to translate', function () {
    $texts = array_merge(...array_map(said(...), array_filter(Recording::all(), fn (stdClass $answer) => spoken($answer) === 'en')));

    expect(count($texts))->toBeGreaterThan(200);
});
