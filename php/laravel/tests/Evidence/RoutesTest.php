<?php

declare(strict_types=1);

use Tests\Evidence\Recording;
use Tests\Evidence\Routes;

it('has the routes that are recorded', function () {
    $routes = Recording::encode(Routes::all())."\n";
    $file = dirname(__DIR__, 2).'/routes.json';
    if (Recording::isOn()) {
        file_put_contents($file, $routes);
    }

    expect($routes)->toBe(file_get_contents($file), 'Read what changed. If it is right, run "make record".');
});
