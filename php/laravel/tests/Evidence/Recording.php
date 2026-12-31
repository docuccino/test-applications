<?php

declare(strict_types=1);

namespace Tests\Evidence;

use Illuminate\Support\Carbon;
use Illuminate\Testing\TestResponse;
use stdClass;
use Symfony\Component\HttpFoundation\BinaryFileResponse;
use Symfony\Component\HttpFoundation\Response;
use Symfony\Component\HttpFoundation\StreamedResponse;

/**
 * evidence.json of this application. README.md at the root explains each key.
 */
final class Recording
{
    private const string FILE = __DIR__.'/../../evidence.json';

    /** Headers that say how an answer was sent, and nothing about the application. */
    private const array UNRECORDED = ['content-type', 'date', 'content-length'];

    public static function isOn(): bool
    {
        return (bool) getenv('RECORD');
    }

    /**
     * @param  TestResponse<Response>  $response
     * @param  array<string, string>  $parameters
     */
    public static function entry(Entry $entry, array $parameters, TestResponse $response): stdClass
    {
        $content = match (true) {
            $response->baseResponse instanceof StreamedResponse => $response->streamedContent(),
            $response->baseResponse instanceof BinaryFileResponse => self::sent($response->baseResponse),
            default => (string) $response->getContent(),
        };

        return (object) [
            'Case' => $entry->case,
            'Method' => $entry->method,
            'Path' => $entry->path,
            'Run' => $entry->run,
            'As' => $entry->as,
            'Given' => $entry->given ?: null,
            'Parameters' => (object) $parameters,
            'Query' => (object) $entry->query,
            ...$entry->rawQuery === null ? [] : ['RawQuery' => $entry->rawQuery],
            'RequestHeaders' => (object) $entry->headers,
            'RequestBody' => $entry->body,
            'Status' => $response->getStatusCode(),
            'Type' => (string) $response->headers->get('Content-Type'),
            'Headers' => (object) self::headers($response),
            'Body' => json_decode($content) ?? preg_replace('/(name="_token" value=")\w+/', '$1<random>', $content),
        ];
    }

    /**
     * @return list<stdClass>
     */
    public static function of(string $run): array
    {
        return array_values(array_filter(self::all(), fn (stdClass $entry) => $entry->Run === $run));
    }

    /**
     * Replace one run, and leave the others as they are.
     *
     * @param  list<stdClass>  $entries
     */
    public static function write(string $run, array $entries): void
    {
        $all = [];
        foreach (array_keys(Reference::runs()) as $name) {
            array_push($all, ...$name === $run ? $entries : self::of($name));
        }
        file_put_contents(self::FILE, self::encode($all)."\n");
    }

    public static function encode(mixed $value): string
    {
        // A picture is no text. What is not becomes a question mark, as in the evidence of the others.
        return json_encode($value, JSON_THROW_ON_ERROR | JSON_INVALID_UTF8_SUBSTITUTE | JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
    }

    /**
     * A client can ask for a part of a file.
     */
    private static function sent(BinaryFileResponse $response): string
    {
        ob_start();
        $response->sendContent();

        return (string) ob_get_clean();
    }

    /**
     * @return list<stdClass>
     */
    public static function all(): array
    {
        if (! is_file(self::FILE)) {
            return [];
        }
        /** @var list<stdClass> $entries */
        $entries = json_decode((string) file_get_contents(self::FILE), flags: JSON_THROW_ON_ERROR);

        return $entries;
    }

    /**
     * An encrypted cookie is another one each time, and the seconds that it has left are counted with the clock of the
     * computer instead of that of the test.
     */
    private static function withoutSecrets(string $header): string
    {
        $header = (string) preg_replace('/\b(XSRF-TOKEN|helpdesk_session|remember_\w+)=[^;,]+/', '$1=<encrypted>', $header);

        $header = (string) preg_replace_callback(
            '/expires=([^;]+); Max-Age=\d+/',
            fn (array $match) => "expires={$match[1]}; Max-Age=".max(0, Carbon::parse($match[1])->getTimestamp() - now()->getTimestamp()),
            $header,
        );

        return (string) preg_replace('/=deleted; expires=[^;]+/', '=deleted; expires=<past>', $header);
    }

    /**
     * @param  TestResponse<Response>  $response
     * @return array<string, string>
     */
    private static function headers(TestResponse $response): array
    {
        $headers = [];
        /** @var array<string, list<string|null>> $sent */
        $sent = $response->headers->all();
        foreach ($sent as $name => $values) {
            if (! in_array($name, self::UNRECORDED, true)) {
                $headers[ucwords($name, '-')] = self::withoutSecrets(implode(', ', $values));
            }
        }
        ksort($headers);

        return $headers;
    }
}
