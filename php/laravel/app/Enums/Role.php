<?php

declare(strict_types=1);

namespace App\Enums;

enum Role: string
{
    case Customer = 'customer';
    case Agent = 'agent';
    case Supervisor = 'supervisor';
    case Billing = 'billing';
    case Technician = 'technician';
}
