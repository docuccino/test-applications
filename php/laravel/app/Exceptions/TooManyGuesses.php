<?php

declare(strict_types=1);

namespace App\Exceptions;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Validator;
use Illuminate\Validation\ValidationException;

/**
 * Somebody guessed too often. A form shows it at the field, and a client gets the headers of any other limit too.
 */
final class TooManyGuesses extends ValidationException
{
    public function __construct(string $field, string $message, private readonly int $limit, private readonly int $seconds)
    {
        $validator = Validator::make([], []);
        $validator->errors()->add($field, $message);
        parent::__construct($validator);
        $this->status(429);
    }

    /**
     * A browser goes back to its form, as after every other mistake.
     */
    public function render(Request $request): ?JsonResponse
    {
        return $request->expectsJson() || $request->is('api/*', 'auth/*')
            ? response()->json(['message' => $this->getMessage(), 'errors' => $this->errors()], 429, [
                'Retry-After' => $this->seconds,
                'X-RateLimit-Limit' => $this->limit,
                'X-RateLimit-Remaining' => 0,
                'X-RateLimit-Reset' => now()->addSeconds($this->seconds)->getTimestamp(),
            ])
            : null;
    }
}
