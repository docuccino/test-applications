<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Course;
use App\Models\Device;
use App\Models\Topic;
use App\Models\User;
use Illuminate\Support\Str;

use function Pest\Laravel\getJson;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;
use function Pest\Laravel\travel;

it('changes nothing when one of the devices is wrong', function (string $wrong) {
    [$first, $second] = Device::factory()->count(2)->create()->modelKeys();
    $course = Course::factory()->hasAttached(Device::query()->findOrFail($first), ['position' => 1])->create();
    $devices = match ($wrong) {
        'the same position twice' => [$first => ['position' => 2], $second => ['position' => 2]],
        'a device that does not exist' => [$first => ['position' => 1], Str::uuid7()->toString() => ['position' => 2]],
        'a place that is no object' => [$first => 1],
        'a list' => [$first],
        default => array_fill_keys(array_map(fn () => Str::uuid7()->toString(), range(1, 41)), ['position' => 1]),
    };

    putJson("/api/framework/courses/{$course->slug}/devices", ['devices' => $devices], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertJsonValidationErrorFor('devices');
    expect($course->devices()->pluck('devices.id')->all())->toBe([$first]);
})->with(['the same position twice', 'a device that does not exist', 'a place that is no object', 'a list', 'too many']);

it('says what went as a list, also when something else stayed', function () {
    [$stays, $goes] = Device::factory()->count(2)->create()->all();
    $course = Course::factory()->hasAttached($stays, ['position' => 1])->hasAttached($goes, ['position' => 2])->create();

    putJson("/api/framework/courses/{$course->slug}/devices", ['devices' => [$stays->id => ['position' => 1]]], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertOk()
        ->assertJsonPath('detached', [$goes->id]);
});

it('lets nobody keep an old copy of a course whose topics changed', function () {
    $course = Course::factory()->create();
    $topic = Topic::query()->create(['name' => 'Cables']);
    $tag = (string) getJson("/api/v2/courses/{$course->slug}")->headers->get('ETag');

    travel(1)->seconds();
    postJson("/api/framework/courses/{$course->slug}/topics/toggle", ['topics' => [$topic->id, $topic->id]], tokenOf(somebody(Role::Technician), 'devices:write'))
        ->assertOk()
        ->assertJsonPath('changes.attached', [$topic->id]);
    app('auth')->forgetGuards();
    getJson("/api/v2/courses/{$course->slug}", ['Authorization' => '', 'If-None-Match' => $tag])->assertOk();
});

it('stores nothing for a form that only asks', function () {
    $form = ['name' => 'New', 'email' => 'new@example.com', 'password' => 'Correct-Horse-9', 'handle' => 'newby', 'born_on' => '1990-05-17', 'plan' => 'personal'];
    postJson('/api/framework/registrations', $form, ['Precognition' => 'true'])->assertNoContent()->assertHeader('Precognition-Success', 'true');
    expect(User::query()->count())->toBe(0);

    // Only a form that asks may leave out rules.
    postJson('/api/framework/registrations', ['name' => 'New'], ['Precognition-Validate-Only' => 'name'])->assertUnprocessable();
    postJson('/api/framework/registrations', [...$form, 'role' => 'supervisor', 'is_admin' => true], ['Precognition-Validate-Only' => 'name'])->assertCreated();
    expect(User::query()->sole()->only('role', 'is_admin'))->toBe(['role' => Role::Customer, 'is_admin' => false]);
});
