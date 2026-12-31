<?php

declare(strict_types=1);

namespace Tests\Evidence;

use stdClass;

/**
 * One request of evidence.json, with the answer of the reference.
 *
 * @phpstan-type RecordedEntry object{
 *     Case: string, Method: string, Path: string, Run: string, As: string, Given: list<string>|null,
 *     Parameters: stdClass, Query: stdClass|null, RawQuery?: string, RequestHeaders: stdClass, RequestBody: mixed, Headers: stdClass, Body: mixed,
 * }
 */
final readonly class Entry
{
    /**
     * @param  list<string>  $given
     * @param  array<string, string>  $parameters
     * @param  array<string, list<string>>  $query
     * @param  array<string, string>  $headers
     */
    public function __construct(
        public string $case,
        public string $method,
        public string $path,
        public string $run,
        public string $as,
        public array $given,
        public array $parameters,
        public array $query,
        public array $headers,
        public mixed $body,
        public mixed $answer = null,
        public ?string $tag = null,
        public ?string $rawQuery = null,
    ) {}

    /**
     * @param  RecordedEntry  $recorded
     */
    public static function from(object $recorded): self
    {
        /** @var array<string, string> $parameters */
        $parameters = (array) $recorded->Parameters;
        /** @var array<string, list<string>> $query */
        $query = (array) $recorded->Query;
        /** @var array<string, string> $headers */
        $headers = (array) $recorded->RequestHeaders;

        return new self(
            $recorded->Case,
            $recorded->Method,
            $recorded->Path,
            $recorded->Run,
            $recorded->As,
            $recorded->Given ?? [],
            $parameters,
            $query,
            $headers,
            $recorded->RequestBody,
            $recorded->Body,
            is_string($recorded->Headers->Etag ?? null) ? $recorded->Headers->Etag : null,
            $recorded->RawQuery ?? null,
        );
    }

    /**
     * The name of the route, in the words that every framework can write.
     */
    public function route(): string
    {
        return $this->method.' '.self::plain($this->path);
    }

    /**
     * {team:slug}, {month?} and {path...} are {team}, {month} and {path}.
     */
    public static function plain(string $path): string
    {
        return (string) preg_replace('/\{(\w+)[^}]*\}/', '{$1}', $path);
    }

    /**
     * The same request, for things that have another id here.
     *
     * @param  array<string, string>  $ids
     */
    public function withIds(array $ids): self
    {
        /** @var array{array<string, string>, mixed, array<string, string>} $here */
        $here = unserialize(strtr(serialize([$this->parameters, $this->body, $this->headers]), $ids));

        return clone($this, ['parameters' => $here[0], 'body' => $here[1], 'headers' => $here[2]]);
    }

    public function inDutch(): self
    {
        return clone($this, ['headers' => [...$this->headers, 'Accept-Language' => 'nl']]);
    }

    public function withBody(mixed $body): self
    {
        return clone($this, ['body' => $body]);
    }

    /**
     * The same request for the link that this application sent.
     *
     * @param  array<string, string>  $parameters
     */
    public function withParameters(array $parameters): self
    {
        return clone($this, ['parameters' => $parameters]);
    }

    /**
     * Of fields with the same name, PHP keeps only the last. So a client of this application sends them as `files[]`.
     */
    public function withListsOfFiles(): self
    {
        if (! $this->body instanceof stdClass || ! is_array($this->body->files ?? null)) {
            return $this;
        }
        /** @var list<object{field: string, name: string, size: int}> $files */
        $files = $this->body->files;
        $times = array_count_values(array_column($files, 'field'));
        $body = clone $this->body;
        $body->files = array_map(fn (object $file) => (object) [
            ...(array) $file,
            'field' => $times[$file->field] > 1 && ! str_ends_with($file->field, '[]') ? $file->field.'[]' : $file->field,
        ], $files);

        return clone($this, ['body' => $body]);
    }
}
