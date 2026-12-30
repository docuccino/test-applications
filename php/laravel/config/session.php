<?php

declare(strict_types=1);

return [

    /*
     * The secret of a second factor waits in the session until a code confirms it. So whoever reads the database must
     * not be able to read a session.
     */

    'encrypt' => true,

];
