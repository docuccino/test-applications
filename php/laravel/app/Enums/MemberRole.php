<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * What somebody does in one team.
 */
enum MemberRole: string
{
    case Lead = 'lead';
    case Agent = 'agent';
}
