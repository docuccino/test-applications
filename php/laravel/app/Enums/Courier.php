<?php

declare(strict_types=1);

namespace App\Enums;

enum Courier: string
{
    case Post = 'post';
    case Harbour = 'harbour';
    case Swift = 'swift';
}
