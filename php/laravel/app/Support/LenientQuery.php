<?php

declare(strict_types=1);

namespace App\Support;

use BackedEnum;
use Illuminate\Http\Request;

/**
 * Reads the query of a list, where a value that makes no sense counts as none. Anybody can send `?order[]=asc`, and the
 * readers of a request fail on a list.
 */
final readonly class LenientQuery
{
    public function __construct(private Request $request) {}

    public function text(string $name, string $default = ''): string
    {
        $value = $this->request->query($name);

        return is_string($value) && $value !== '' ? $value : $default;
    }

    public function number(string $name, int $default, int $min = PHP_INT_MIN): int
    {
        return filter_var($this->text($name), FILTER_VALIDATE_INT, ['options' => ['default' => $default, 'min_range' => $min]]);
    }

    /**
     * @template T of BackedEnum
     *
     * @param  class-string<T>  $enum
     * @return list<T>
     */
    public function enums(string $name, string $enum): array
    {
        $found = [];
        foreach ((array) $this->request->query($name) as $value) {
            $case = is_string($value) ? $enum::tryFrom($value) : null;
            if ($case !== null) {
                $found[] = $case;
            }
        }

        return $found;
    }
}
