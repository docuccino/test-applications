<?php

declare(strict_types=1);

return [

    /*
     * Only the portal is for browsers on other sites. It takes tokens and no cookies from them.
     */

    'paths' => ['api/v2/*'],

    'allowed_methods' => ['*'],

    'allowed_origins' => ['*'],

    'allowed_origins_patterns' => [],

    'allowed_headers' => ['*'],

    'exposed_headers' => [],

    'max_age' => 0,

    'supports_credentials' => false,

];
