<?php

declare(strict_types=1);

return [

    /*
     * Without these, nobody can sign in with Google. On your own machine a pretended Google is in its place: see
     * App\Auth\PretendGoogle.
     */

    'google' => [
        'client_id' => env('GOOGLE_CLIENT_ID'),
        'client_secret' => env('GOOGLE_CLIENT_SECRET'),
        'redirect' => '/auth/google/callback',
    ],

];
