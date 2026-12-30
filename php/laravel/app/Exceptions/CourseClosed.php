<?php

declare(strict_types=1);

namespace App\Exceptions;

use Exception;
use Illuminate\Contracts\Debug\ShouldntReport;
use Illuminate\Http\JsonResponse;

final class CourseClosed extends Exception implements ShouldntReport
{
    public function render(): JsonResponse
    {
        return response()->json(['error' => 'course_closed', 'message' => __('This course is closed.')], 410);
    }
}
