<?php

declare(strict_types=1);

namespace Tests\Evidence;

use Illuminate\Support\Facades\Route;
use stdClass;

/**
 * What go/laravel recorded. This application gets the same requests, and those of its own in OwnRuns.
 *
 * @phpstan-import-type RecordedEntry from Entry
 */
final class Reference
{
    /** What `Given` leaves out in these, such as that a flag is off. OwnRuns has the requests with all that they need. */
    private const array SAY_TOO_LITTLE = ['voice guides', 'social sign-in'];

    /** @var array<string, list<Entry>>|null */
    private static ?array $runs = null;

    /** @var list<string>|null */
    private static ?array $routes = null;

    /** @var list<string>|null */
    private static ?array $frameworkRoutes = null;

    /**
     * @return array<string, list<Entry>>
     */
    public static function runs(): array
    {
        if (self::$runs === null) {
            /** @var list<RecordedEntry> $entries */
            $entries = self::read('go/laravel/evidence.json');
            self::$runs = [];
            foreach ($entries as $entry) {
                self::$runs[$entry->Run][] = Entry::from($entry);
            }
            self::$runs = array_diff_key(self::$runs, array_flip(self::SAY_TOO_LITTLE)) + OwnRuns::all();
        }

        return self::$runs;
    }

    /**
     * The requests of a run that are not to a route of the reference's own framework, unless this one has that route too.
     *
     * @return list<Entry>
     */
    public static function shared(string $run): array
    {
        return array_values(array_filter(
            self::runs()[$run] ?? [],
            fn (Entry $entry) => array_intersect(self::names($entry), self::frameworkRoutes()) === [] || in_array($entry->route(), self::ownRoutes(), true),
        ));
    }

    /**
     * The shared requests of a run whose path is written here.
     *
     * @return list<Entry>
     */
    public static function playable(string $run): array
    {
        $own = self::ownRoutes();
        $paths = array_map(fn (string $route) => explode(' ', $route)[1], $own);

        return array_values(array_filter(
            self::shared($run),
            // A method that the reference refuses is refused here too, but a route of it may still be missing.
            fn (Entry $entry) => in_array(Entry::plain($entry->path), $paths, true)
                && (array_intersect(self::names($entry), self::routes()) === [] || in_array($entry->route(), $own, true)),
        ));
    }

    /**
     * @return list<string>
     */
    private static function names(Entry $entry): array
    {
        return [$entry->route(), 'ANY '.Entry::plain($entry->path)];
    }

    public static function read(string $file): mixed
    {
        $content = file_get_contents(dirname(__DIR__, 4).'/'.$file);

        return json_decode((string) $content, flags: JSON_THROW_ON_ERROR);
    }

    /**
     * @return list<string>
     */
    private static function routes(): array
    {
        if (self::$routes === null) {
            /** @var list<object{methods: list<string>, uri: string}&stdClass> $routes */
            $routes = self::read('go/laravel/routes.json');
            self::$routes = [];
            foreach ($routes as $route) {
                foreach ($route->methods ?: ['ANY'] as $method) {
                    self::$routes[] = $method.' '.Entry::plain($route->uri);
                }
            }
        }

        return self::$routes;
    }

    /**
     * @return list<string>
     */
    private static function frameworkRoutes(): array
    {
        /** @var object{applications: object{'go/laravel': object{framework_routes: list<string>}}} $features */
        $features = self::read('features.json');

        return self::$frameworkRoutes ??= $features->applications->{'go/laravel'}->framework_routes;
    }

    /**
     * @return list<string>
     */
    private static function ownRoutes(): array
    {
        $names = [];
        foreach (Route::getRoutes()->getRoutes() as $route) {
            foreach ($route->methods() as $method) {
                $names[] = $method.' '.Entry::plain('/'.ltrim($route->uri(), '/'));
            }
        }

        return $names;
    }
}
