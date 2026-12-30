<?php

declare(strict_types=1);

namespace App\Enums;

/**
 * What is not there for everybody. AppServiceProvider says for whom it is.
 */
enum Feature: string
{
    case LoanDesk = 'loan-desk';
    case PassLayout = 'pass-layout';
    case VoiceGuides = 'voice-guides';
}
