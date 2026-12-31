<?php

declare(strict_types=1);

namespace App\Support;

use Closure;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Validation\ValidationException;

/**
 * The rules of a form ask whether a value is free. Of two requests at once both hear that it is, and the database
 * refuses the second. That one gets the answer of the form too.
 */
final class Taken
{
    /**
     * @template T
     *
     * @param  Closure(): T  $write
     * @return T
     */
    public static function orWrite(string $field, Closure $write, ?string $message = null): mixed
    {
        try {
            return $write();
        } catch (UniqueConstraintViolationException) {
            throw ValidationException::withMessages([
                $field => $message ?? trans('validation.unique', ['attribute' => trans()->has($label = "validation.attributes.{$field}") ? trans($label) : str_replace('_', ' ', $field)]),
            ]);
        }
    }
}
