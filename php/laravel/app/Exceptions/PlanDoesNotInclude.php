<?php

declare(strict_types=1);

namespace App\Exceptions;

use App\Enums\Plan;
use Illuminate\Http\JsonResponse;
use Symfony\Component\HttpKernel\Exception\HttpException;

/**
 * The customer has to pay more for this. The answer says for which plan.
 */
final class PlanDoesNotInclude extends HttpException
{
    public function __construct(private readonly Plan $plan, private readonly Plan $required)
    {
        parent::__construct(402, "The {$plan->value} plan does not include this.");
    }

    public function render(): JsonResponse
    {
        return response()->json(['message' => $this->getMessage(), 'plan' => $this->plan, 'required_plan' => $this->required], 402);
    }
}
