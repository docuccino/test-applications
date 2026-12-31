<?php

declare(strict_types=1);

use App\Enums\Role;
use Symfony\Component\HttpFoundation\Cookie;
use Tests\Browser;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\putJson;

it('says which cookies the browser has to keep, and for how long', function () {
    $cookies = putJson('/api/v2/preferences', ['language' => 'nl', 'contrast' => 'high'])->assertOk()->headers->getCookies();
    [$language, $contrast] = $cookies;

    expect([$language->getValue(), $language->getPath(), $language->isHttpOnly(), $language->getSameSite()])->toBe(['nl', '/', true, 'lax'])
        ->and($language->getMaxAge())->toBe(365 * 24 * 60 * 60)
        ->and([$contrast->getValue(), $contrast->getPath(), $contrast->isHttpOnly(), $contrast->getSameSite()])->toBe(['high', '/api', false, 'strict'])
        ->and($contrast->getExpiresTime())->toBe(0);
});

it('forgets each cookie where it was kept', function () {
    $set = putJson('/api/v2/preferences', ['language' => 'nl', 'contrast' => 'high'])->headers->getCookies();
    $forgotten = deleteJson('/api/v2/preferences')->assertNoContent()->headers->getCookies();
    $place = fn (Cookie $cookie) => [$cookie->getName(), $cookie->getPath()];

    expect(array_map($place, $forgotten))->toBe(array_map($place, $set))
        ->and($forgotten[0]->isCleared())->toBeTrue()
        ->and($forgotten[1]->isCleared())->toBeTrue();
});

it('sends back nothing but one of the choices in a cookie', function (mixed $language) {
    putJson('/api/v2/preferences', ['language' => $language])
        ->assertUnprocessable()
        ->assertHeaderMissing('Set-Cookie');
})->with([["nl\r\nSet-Cookie: admin=1"], [['nl']], ['NL'], [true]]);

it('knows the choice of somebody on a page of ours too', function () {
    $browser = Browser::of(somebody(Role::Customer));
    $browser->json('PUT', '/api/v2/preferences', ['language' => 'nl', 'contrast' => 'high'])->assertOk();

    $browser->json('GET', '/api/v2/preferences')->assertOk()->assertExactJson(['language' => 'nl', 'contrast' => true]);
});

it('has the normal contrast when nobody chose another', function () {
    putJson('/api/v2/preferences', ['language' => 'nl'])->assertOk()->assertExactJson(['language' => 'nl', 'contrast' => 'normal'])->assertPlainCookie('helpdesk_contrast', 'normal');
});
