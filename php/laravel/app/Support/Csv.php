<?php

declare(strict_types=1);

namespace App\Support;

/**
 * Writes the rows of a CSV file to the answer.
 */
final class Csv
{
    /**
     * @param  list<string>  $cells
     */
    public static function write(array $cells): void
    {
        $output = fopen('php://output', 'w') ?: throw new \RuntimeException('There is no output to write to.');
        fputcsv($output, array_map(self::cell(...), $cells), escape: '');
        fclose($output);
    }

    /**
     * A spreadsheet runs a cell that begins like a formula. A quote before it makes it text again.
     */
    public static function cell(string $text): string
    {
        return preg_match('/^[=+\-@\t\r\n]/', $text) === 1 ? "'{$text}" : $text;
    }
}
