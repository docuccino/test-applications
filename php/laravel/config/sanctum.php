<?php

declare(strict_types=1);

use Illuminate\Cookie\Middleware\EncryptCookies;
use Illuminate\Foundation\Http\Middleware\PreventRequestForgery;
use Laravel\Sanctum\Http\Middleware\AuthenticateSession;
use Laravel\Sanctum\Sanctum;

return [

    /*
     * Our own pages may use the session with the API. A page of another host sends a token.
     */

    'stateful' => [Sanctum::$currentRequestHostPlaceholder],

    'guard' => ['web'],

    /*
     * A token lives until its own expires_at, or for ever.
     */

    'expiration' => null,

    /*
     * With a prefix of our own, a scanner finds a token that somebody commits.
     */

    'token_prefix' => 'helpdesk_',

    /*
     * The cookie against forged requests comes from /csrf-cookie.
     */

    'routes' => false,

    /*
     * A session with the API gets the same checks as one with a page.
     */

    'middleware' => [
        'authenticate_session' => AuthenticateSession::class,
        'encrypt_cookies' => EncryptCookies::class,
        'validate_csrf_token' => PreventRequestForgery::class,
    ],

];
