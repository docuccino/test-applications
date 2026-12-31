<?php

declare(strict_types=1);

namespace App\Billing;

use Illuminate\Database\Eloquent\ModelNotFoundException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Str;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpKernel\Exception\HttpExceptionInterface;
use Throwable;

/**
 * Billing has one shape for its errors, the problem details of RFC 9457. An error with a shape of its own keeps it.
 */
final class Problem
{
    /** The statuses that mean the same thing everywhere in billing. */
    private const array TYPES = [404 => 'not-found', 405 => 'method-not-allowed', 409 => 'conflict', 429 => 'slow-down'];

    public static function covers(Request $request): bool
    {
        return $request->is('api/invoices', 'api/invoices/*', 'api/credits', 'api/credits/*', 'api/rates/*', 'api/terminals/*');
    }

    /**
     * What to answer in place of the answer that Laravel made of an error.
     */
    public static function of(Request $request, Throwable $e, Response $response): Response
    {
        $status = $response->getStatusCode();
        $answer = $response instanceof JsonResponse ? $response->getData(true) : [];
        $message = data_get($answer, 'message');

        $problem = match (true) {
            // What went wrong here is not for others, unless we wrote it for them.
            $status >= 500 => ['type' => 'about:blank', 'title' => self::title($status), ...self::whatToDo($e)],
            $e instanceof InsufficientFunds => [
                'type' => self::type('insufficient-funds'),
                'title' => 'Not enough on the credit',
                'detail' => $message,
                'balance' => $e->balance,
            ],
            is_array($errors = data_get($answer, 'errors')) => [
                'type' => self::type('invalid-params'),
                'title' => 'Some of what you sent is not right',
                'invalid_params' => array_map(fn (int|string $name, mixed $reasons) => ['name' => $name, 'reasons' => $reasons], array_keys($errors), $errors),
            ],
            isset(self::TYPES[$status]) => [
                'type' => self::type(self::TYPES[$status]),
                'title' => self::title($status),
                'detail' => self::missing($e) ?? $message,
            ],
            default => null,
        };
        if ($problem === null) {
            return $response;
        }

        // The headers stay, such as Retry-After, and the Allow that a 405 has to have.
        $headers = $response->headers->all();
        unset($headers['content-type'], $headers['content-length']);

        return response()->json([...$problem, 'status' => $status, 'instance' => '/'.$request->path()], $status, $headers)
            ->header('Content-Type', 'application/problem+json');
    }

    private static function type(string $name): string
    {
        return 'https://example.com/problems/'.$name;
    }

    /**
     * @return array{detail?: string}
     */
    private static function whatToDo(Throwable $e): array
    {
        return $e instanceof HttpExceptionInterface && $e->getMessage() !== '' ? ['detail' => $e->getMessage()] : [];
    }

    private static function title(int $status): string
    {
        return Response::$statusTexts[$status] ?? 'Error';
    }

    private static function missing(Throwable $e): ?string
    {
        $cause = $e->getPrevious();

        return $cause instanceof ModelNotFoundException ? 'There is no such '.Str::lower(class_basename($cause->getModel())).'.' : null;
    }
}
