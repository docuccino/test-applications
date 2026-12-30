<?php

declare(strict_types=1);

return [

    /*
     * "database" searches with LIKE in the table itself, so it needs no service and no index.
     */

    'driver' => env('SCOUT_DRIVER', 'database'),

];
