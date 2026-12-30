<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\StoreFeedbackRequest;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\Log;

final class FeedbackController
{
    /**
     * Take the form that customers fill in after a course, and thank them in their own language.
     */
    public function store(StoreFeedbackRequest $request): JsonResponse
    {
        Log::info('feedback', ['score' => $request->integer('score')]);

        return response()->json([
            'message' => trans_choice('Thank you for coming.|Thank you all :count for coming.', $request->integer('course.seats', 1)),
            'liked' => $request->array('liked'),
            'answers' => (object) $request->array('answers'),
        ], 201);
    }
}
