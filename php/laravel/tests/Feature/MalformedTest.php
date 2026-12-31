<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Device;
use App\Models\Maker;
use App\Models\Storeroom;
use App\Models\Ticket;
use Illuminate\Http\UploadedFile;
use Illuminate\Routing\Route;
use Illuminate\Support\Facades\Password;
use Illuminate\Support\Facades\Route as Router;
use Illuminate\Support\Facades\Storage;
use Tests\Browser;

use function Pest\Laravel\call;
use function Pest\Laravel\getJson;
use function Pest\Laravel\post;
use function Pest\Laravel\postJson;
use function Pest\Laravel\putJson;

it('says that a query is no UTF-8, on every list', function () {
    $token = tokenOf(somebody(Role::Billing, admin: true), '*');
    $lists = collect(Router::getRoutes()->getRoutes())
        ->filter(fn (Route $route) => in_array('GET', $route->methods(), true) && str_starts_with($route->uri(), 'api/') && $route->parameterNames() === [] && $route->getDomain() === null)
        ->each(function (Route $route) use ($token): void {
            foreach (['sort=%ff', 'filter[%ff]=1', 'where[stage]=%ff', 'cursor=%c3%28'] as $query) {
                app('auth')->forgetGuards();
                $status = getJson("/{$route->uri()}?{$query}", $token)->getStatusCode();
                // Some routes turn this user away before they read anything.
                expect($status)->toBeIn([400, 401, 402, 403, 404], "{$route->uri()}?{$query}");
            }
        });
    expect(count($lists))->toBeGreaterThan(20);

    foreach (['users', 'articles', 'customers', 'tags', 'tickets', 'v2/courses'] as $list) {
        getJson("/api/{$list}?sort=%ff", $token)->assertBadRequest();
    }
    getJson('/api/v2/courses?where[stage]=%ff')->assertBadRequest();
});

it('says that a path is no UTF-8', function () {
    foreach (['/api/articles/%ff', '/api/v2/rates/%ff', '/help/%ff', '/passwords/reset/%ff'] as $path) {
        getJson($path)->assertBadRequest();
    }
});

it('says that a form is no UTF-8', function () {
    post('/api/v2/feedback', ['name' => "\xff", 'score' => 5, 'consent' => '1'], ['Accept' => 'application/json'])->assertBadRequest();
    (new Browser)->post('/contact', ['email' => "\xff", 'message' => 'Hello'])->assertBadRequest();
});

it('keeps no name of a file that cannot be read', function () {
    Storage::fake('local');
    $ticket = Ticket::factory()->create();
    $file = UploadedFile::fake()->createWithContent("na\xffme.txt", 'Hello');

    post("/api/tickets/{$ticket->id}/attachments", ['files' => [$file]], ['Accept' => 'application/json', ...tokenOf(somebody(), 'tickets:write')])->assertBadRequest();
    expect($ticket->attachments()->count())->toBe(0);
});

it('takes no null byte in a new password', function () {
    $password = "Correct-Horse\0-9";
    postJson('/api/v2/registrations', ['name' => 'New', 'email' => 'new@example.com', 'password' => $password, 'handle' => 'newby', 'born_on' => '1990-05-17', 'plan' => 'personal'])
        ->assertJsonValidationErrorFor('password');

    $user = somebody();
    (new Browser)->json('POST', '/passwords/reset', ['token' => Password::createToken($user), 'email' => $user->email, 'password' => $password, 'password_confirmation' => $password])
        ->assertJsonValidationErrorFor('password');
    Browser::of($user)->json('PUT', '/api/profile/password', ['current_password' => 'password', 'password' => $password, 'password_confirmation' => $password])
        ->assertJsonValidationErrorFor('password');
});

it('repeats no header or cookie that is no UTF-8', function () {
    getJson('/api/v2/courses/first-router', ['Helpdesk-Version' => "\xff"])
        ->assertBadRequest()
        ->assertExactJson(['message' => 'The version "?" does not exist.']);

    foreach (["\xff", 'de', ''] as $language) {
        call('GET', '/api/v2/preferences', cookies: ['helpdesk_language' => $language, 'helpdesk_contrast' => "\xff"], server: ['HTTP_ACCEPT' => 'application/json'])
            ->assertNoContent();
    }
    call('GET', '/api/v2/preferences', cookies: ['helpdesk_language' => 'nl', 'helpdesk_contrast' => "\xff"])
        ->assertExactJson(['language' => 'nl', 'contrast' => false]);
});

it('refuses numbers that are too large, and too many levels, wherever they are', function () {
    $device = Device::factory()->create();
    $storeroom = Storeroom::factory()->create();
    $technician = tokenOf(somebody(Role::Technician), 'devices:write', 'tickets:write');
    $send = fn (string $method, string $path, string $body) => call($method, $path, server: [
        'CONTENT_TYPE' => 'application/json', 'HTTP_ACCEPT' => 'application/json', 'HTTP_AUTHORIZATION' => $technician['Authorization'],
    ], content: $body);

    foreach (['1e999', '-1e999', '1e30', '9223372036854775807', '9223372036854775808'] as $number) {
        $send('PATCH', "/api/v2/devices/{$device->id}", '{"purchased_on":'.$number.'}')->assertJsonValidationErrorFor('purchased_on');
        $send('POST', '/api/v2/devices', '{"maker_id":'.$number.'}')->assertJsonValidationErrorFor('maker_id');
        $send('POST', "/api/v2/devices/{$device->id}/inspections", '{"findings":[{"severity":'.$number.'}]}')->assertJsonValidationErrorFor('findings.0.severity');
    }
    $sensor = ['address' => '192.0.2.7', 'gateway' => '192.0.2.1', 'mac' => '00:00:5e:00:53:01', 'calibration' => 'AAAA'];
    foreach (['{"a":1e999}', str_repeat('[', 500).str_repeat(']', 500)] as $extra) {
        putJson("/api/v2/storerooms/{$storeroom->id}/sensor", [...$sensor, 'extra' => $extra], $technician)->assertJsonValidationErrorFor('extra');
    }
    $send('POST', "/api/v2/devices/{$device->id}/inspections", str_repeat('[', 500).str_repeat(']', 500))->assertBadRequest();
});

it('refuses a query that does not parse', function (string $query) {
    call('GET', "/api/v2/courses?{$query}", server: ['HTTP_ACCEPT' => 'application/json'])->assertBadRequest()->assertExactJson(['message' => 'The query string is malformed.']);
})->with(['with=topics;opening', 'page=%zz', 'page=%', 'where[stage]=%ff', 'x[=1', 'x]=1', '[=1', '[]=1', 'fields[=1', 'filter[title=pass', 'x%5B=1']);

it('knows every field that a list may leave out', function (string $list) {
    $maker = Maker::factory()->create();
    $token = tokenOf(somebody(Role::Supervisor, admin: true), '*');
    $list = str_replace('{maker}', (string) $maker->id, $list);

    foreach (['fields[x]=a', 'fields[x]=a,b&fields[y]=c', 'fields[x][]=a', 'fields=nope', 'fields[]=nope'] as $query) {
        app('auth')->forgetGuards();
        getJson("{$list}?{$query}", $token)->assertBadRequest()->assertJsonStructure(['message']);
    }
    foreach (['fields=', 'fields[x]=', 'fields[x][y]=a', 'fields=,', 'fields=.', 'fields=x.a|b', 'fields[tags]=*', 'fields[tags][0][a]=b', 'sort[a]=b', 'include[a]=b', 'filter=1', 'a=1&a[b]=2', 'x[10001]=1'] as $query) {
        app('auth')->forgetGuards();
        expect(getJson("{$list}?{$query}", $token)->getStatusCode())->toBeLessThan(500, $query);
    }
})->with(['/api/articles', '/api/tickets', '/api/customers', '/api/admin/users', '/api/tags', '/api/v2/courses', '/api/framework/makers', '/api/framework/makers/{maker}']);
