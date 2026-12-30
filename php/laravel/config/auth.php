<?php

declare(strict_types=1);

return [

    /*
     * The screens at the service desks sign in with a key in place of a user. See App\Auth\ScreenKey.
     */

    'guards' => [
        'screen' => ['driver' => 'screen'],
        'old-screen' => ['driver' => 'old-screen'],
    ],

    /*
     * A wrong password takes at least this long, in microseconds, and so does an address without an account. It has to be
     * more than your server needs to check a hash. Otherwise the time tells who has an account.
     */

    'timebox_duration' => (int) env('AUTH_TIMEBOX', 500_000),

];
