<?php

declare(strict_types=1);

namespace App\Billing;

use Exception;
use Illuminate\Http\JsonResponse;

/**
 * Only a person can help with this, so the answer says whom to call.
 */
final class CreditFrozen extends Exception
{
    public function __construct(private readonly string $ticket)
    {
        parent::__construct("The credit is frozen, see {$ticket}.");
    }

    public function render(): JsonResponse
    {
        return response()->json(['frozen' => 'Call us about this credit.', 'ticket' => $this->ticket], 403);
    }
}
