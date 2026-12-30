<?php

declare(strict_types=1);

return [

    /*
     * Who has a feature follows from the account, and an account can change. So the answer is worked out for each
     * request, and never kept in the database.
     */

    'default' => 'array',

    'stores' => [
        'array' => ['driver' => 'array'],
    ],

];
