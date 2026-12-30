<?php

declare(strict_types=1);

use function Pest\Laravel\getJson;

it('says which application answered, also when it is an error', function (string $path, int $status) {
    getJson($path)->assertStatus($status)->assertHeader('Server-Timing', 'edge;desc="helpdesk"');
})->with([
    'an answer' => ['/api/ping', 200],
    'an error' => ['/api/nothing', 404],
]);
