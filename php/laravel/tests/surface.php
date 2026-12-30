<?php

declare(strict_types=1);

/*
 * What the framework offers at the versions in composer.lock. The skill
 * check-coverage uses it.
 *
 *     php tests/surface.php write   writes surface.json: every page and part
 *     php tests/surface.php news    prints what changed since the versions in coverage.json
 */

use Composer\InstalledVersions;

require __DIR__.'/../vendor/autoload.php';

/** The packages that shape a request or an answer, with the folders of their docs and code. */
const PACKAGES = [
    'laravel/framework' => ['docs' => null, 'code' => 'src/Illuminate'],
    'laravel/docs' => ['docs' => '.', 'code' => null],
    'laravel/pennant' => ['docs' => null, 'code' => 'src'],
    'laravel/scout' => ['docs' => null, 'code' => 'src'],
    'laravel/socialite' => ['docs' => null, 'code' => 'src'],
    'laravel/sanctum' => ['docs' => null, 'code' => 'src'],
    'spatie/laravel-data' => ['docs' => 'docs', 'code' => 'src'],
    'spatie/laravel-query-builder' => ['docs' => 'docs', 'code' => 'src'],
];

exit(match ($argv[1] ?? '') {
    'write' => write(),
    'news' => news(),
    default => fail('usage: php tests/surface.php write | news'),
});

function write(): int
{
    $surface = [];
    foreach (PACKAGES as $package => $folders) {
        $root = (string) InstalledVersions::getInstallPath($package);
        $surface[] = [
            'package' => $package,
            'version' => version($package),
            'pages' => $folders['docs'] === null ? [] : pages($root, $folders['docs']),
            'parts' => $folders['code'] === null ? [] : parts($root.'/'.$folders['code']),
        ];
    }
    file_put_contents(__DIR__.'/../surface.json', json_encode($surface, JSON_THROW_ON_ERROR | JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES)."\n");

    return 0;
}

/** The docs of Laravel have no versions, so theirs is the commit. */
function version(string $package): string
{
    return $package === 'laravel/docs'
        ? (string) InstalledVersions::getReference($package)
        : (string) InstalledVersions::getPrettyVersion($package);
}

/** @return list<string> */
function pages(string $root, string $folder): array
{
    $pages = [];
    $files = new RecursiveIteratorIterator(new RecursiveDirectoryIterator($root.'/'.$folder, FilesystemIterator::SKIP_DOTS));
    /** @var SplFileInfo $file */
    foreach ($files as $file) {
        if ($file->getExtension() === 'md') {
            $pages[] = str_replace([$root.'/./', $root.'/'], '', $file->getPathname());
        }
    }
    sort($pages);

    return $pages;
}

/** @return list<string> */
function parts(string $folder): array
{
    $parts = array_map(basename(...), glob($folder.'/*', GLOB_ONLYDIR) ?: []);
    if (glob($folder.'/*.php') !== []) {
        array_unshift($parts, '.');
    }

    return $parts;
}

function news(): int
{
    /** @var array{looked: array<string, array{version: string, on: string}>} $coverage */
    $coverage = json_decode((string) file_get_contents(__DIR__.'/../coverage.json'), true, flags: JSON_THROW_ON_ERROR);
    foreach (array_keys(PACKAGES) as $package) {
        $now = version($package);
        $looked = $coverage['looked'][$package] ?? ['version' => '', 'on' => ''];
        if ($looked['version'] === $now) {
            echo "{$package}: nothing new since {$now}, looked at on {$looked['on']}.\n";

            continue;
        }
        echo "{$package}: from \"{$looked['version']}\" to {$now}\n\n";
        if ($package === 'laravel/docs') {
            echo "Read https://github.com/laravel/docs/compare/{$looked['version']}...{$now}\n\n";

            continue;
        }
        $changes = file_get_contents("https://raw.githubusercontent.com/{$package}/{$now}/CHANGELOG.md");
        if ($changes === false) {
            return fail("The changelog of {$package} could not be read. Look at https://github.com/{$package}/releases.");
        }
        echo since($changes, $looked['version']), "\n";
    }

    return 0;
}

/** A changelog above the heading of a version, or all of it when it has no such heading. */
function since(string $changes, string $version): string
{
    $found = $version !== '' && preg_match('/^## \[?'.preg_quote($version, '/').'\b/m', $changes, $match, PREG_OFFSET_CAPTURE) === 1;

    return $found ? substr($changes, 0, $match[0][1]) : $changes;
}

function fail(string $message): int
{
    fwrite(STDERR, $message."\n");

    return 1;
}
