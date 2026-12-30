<?php

declare(strict_types=1);

use Tests\Evidence\Player;
use Tests\Evidence\Recording;
use Tests\Evidence\Reference;
use Tests\Evidence\World;
use Tests\TestCase;

// `make record` writes what the application answers. Without it, this test says
// what is no longer as it was recorded.
it('answers a run of the reference as it is recorded', function (string $run) {
    /** @var TestCase $this */
    $entries = Reference::playable($run);
    $player = $entries === [] ? null : new Player($this, $run);
    $answers = $player === null ? [] : array_map($player->play(...), $entries);
    if (Recording::isOn()) {
        Recording::write($run, $answers);
    }

    expect(Recording::encode($answers))->toBe(Recording::encode(Recording::of($run)), 'Read what changed. If it is right, run "make record".');
})->with(fn () => array_keys(Reference::runs()));

// Before there are routes, this shows that every run can be played.
it('can bring about what every request of the reference needs', function (string $run) {
    /** @var TestCase $this */
    $entries = Reference::shared($run);
    if ($entries === []) {
        return;
    }
    $player = new Player($this, $run);
    foreach ($entries as $entry) {
        if (array_intersect($entry->given, World::UNWRITTEN) === []) {
            $player->prepare($entry);
        }
    }
})->with(fn () => array_keys(Reference::runs()))->throwsNoExceptions();
