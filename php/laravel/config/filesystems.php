<?php

declare(strict_types=1);

return [

    'default' => env('FILESYSTEM_DISK', 'local'),

    /*
     * "local" is private: only a route that asks a policy first sends such a file.
     * Without a host, the address of a public file is on the host that was asked.
     */

    'disks' => [

        'local' => [
            'driver' => 'local',
            'root' => storage_path('app/private'),
            'serve' => false,
            'throw' => true,
        ],

        /*
         * What clients send here themselves, with a link that Laravel signed. It is a disk of its own, so that such a link
         * never reaches another file, and nothing uses what is on it before somebody has looked.
         */
        'incoming' => [
            'driver' => 'local',
            'root' => storage_path('app/incoming'),
            'url' => '/uploads',
            'serve' => true,
            'throw' => true,
        ],

        'public' => [
            'driver' => 'local',
            'root' => storage_path('app/public'),
            // Without a host, so that a link has the one that was asked.
            'url' => '/storage',
            'visibility' => 'public',
            'throw' => true,
        ],

    ],

    'links' => [
        public_path('storage') => storage_path('app/public'),
    ],

];
