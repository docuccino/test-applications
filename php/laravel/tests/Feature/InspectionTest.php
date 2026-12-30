<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use App\Models\Inspection;

use function Pest\Laravel\postJson;

/**
 * @param  array<string, mixed>  $fields
 * @return array<string, mixed>
 */
function aReport(array $fields = []): array
{
    return ['inspector' => 'Sam Hill', 'inspected_at' => '2026-11-30 14:15', 'grade' => 2, ...$fields];
}

it('is for technicians that may write devices', function () {
    $path = '/api/v2/devices/'.Device::factory()->create()->id.'/inspections';

    postJson($path, aReport())->assertUnauthorized();
    postJson($path, aReport(), tokenOf(somebody(Role::Supervisor, admin: true), '*'))->assertForbidden();
    postJson($path, aReport(), tokenOf(somebody(Role::Technician), 'devices:read'))->assertForbidden();
    expect(Inspection::query()->count())->toBe(0);
});

it('belongs to the device of the path, and keeps nothing that it does not know', function () {
    $device = Device::factory()->create();
    $other = Device::factory()->create();
    postJson("/api/v2/devices/{$device->id}/inspections", aReport([
        'id' => 99, 'device_id' => $other->id, 'findings' => [['area' => 'case', 'severity' => 2, 'secret' => 'x', 'repair' => ['repairer' => 'Lee', 'hours' => 1, 'max_hours' => 2, 'x' => 1]]],
    ]), tokenOf(somebody(Role::Technician), 'devices:write'))->assertCreated();

    $kept = Inspection::query()->sole();
    expect($kept->device_id)->toBe($device->id)->and($kept->id)->not->toBe(99)
        ->and($kept->findings)->toEqual([['area' => 'case', 'severity' => 2, 'position' => [0, 0], 'actions' => []]]);
});

it('refuses a report that makes no sense', function (array $fields, string $error) {
    postJson('/api/v2/devices/'.Device::factory()->create()->id.'/inspections', array_merge(aReport(), $fields), tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertUnprocessable()->assertJsonValidationErrors($error);
})->with([
    [['grade' => ['a']], 'grade'], [['grade' => 4], 'findings'], [['grade' => '5', 'findings' => []], 'findings'],
    [['findings' => ['x']], 'findings.0'], [['findings' => [['area' => ['case'], 'severity' => 1]]], 'findings.0.area'],
    [['findings' => [['area' => 'case', 'severity' => '3']]], 'findings.0.note'],
    [['findings' => [['area' => 'case', 'severity' => '1', 'repair' => ['repairer' => 'Lee', 'hours' => 1, 'max_hours' => 2]]]], 'findings.0.repair'],
    [['findings' => [['area' => 'case', 'severity' => 2, 'position' => [[1], 2]]]], 'findings.0.position.0'],
    [['findings' => [['area' => 'case', 'severity' => 2, 'actions' => [['clean']]]]], 'findings.0.actions.0'],
    [['climate' => ['low' => 2, 'high' => 1]], 'climate.high'], [['inspected_at' => '30/11/2026'], 'inspected_at'],
]);

it('refuses a report that is too long, before it reads it', function () {
    $path = '/api/v2/devices/'.Device::factory()->create()->id.'/inspections';
    postJson($path, aReport(['x' => str_repeat('x', 5000)]))->assertUnauthorized();
    postJson($path, aReport(['x' => str_repeat('x', 5000)]), tokenOf(somebody(Role::Technician), 'devices:write'))->assertStatus(413);
});
