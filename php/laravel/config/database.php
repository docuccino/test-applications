<?php

declare(strict_types=1);

return [

    /*
     * The rest is as in the framework.
     */

    'connections' => [

        'sqlite' => [
            'driver' => 'sqlite',
            'database' => env('DB_DATABASE', database_path('database.sqlite')),
            'prefix' => '',
            'foreign_key_constraints' => true,
            'busy_timeout' => 5000,
            'journal_mode' => 'WAL',
            // SQLite locks no rows. So a transaction that reads before it writes keeps all others out from its start.
            'transaction_mode' => 'IMMEDIATE',
        ],

    ],

];
