<?php

declare(strict_types=1);

namespace App\Support;

use Illuminate\Pagination\Cursor;

/**
 * Checks the cursor of a client. It is only JSON in Base64, and Laravel answers with a 500 when a column is missing in it.
 */
final class Cursors
{
    /**
     * @param  string  ...$columns  the ones that the list is ordered by
     * @return string the cursor, or nothing when it is damaged, which is the first page
     */
    public static function clean(mixed $cursor, string ...$columns): string
    {
        return is_string($cursor) && self::isGood($cursor, ...$columns) ? $cursor : '';
    }

    public static function isGood(string $cursor, string ...$columns): bool
    {
        $values = Cursor::fromEncoded($cursor)?->toArray() ?? [];

        return array_all($columns, fn (string $column) => is_scalar($values[$column] ?? null)) && is_bool($values['_pointsToNextItems'] ?? null);
    }
}
