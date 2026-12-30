<?php

declare(strict_types=1);

namespace Tests;

use Illuminate\Contracts\Console\Kernel;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Testing\TestCase as BaseTestCase;
use Illuminate\Support\Env;

abstract class TestCase extends BaseTestCase
{
    /**
     * Your own .env must not change what the tests see, so they read .env.example.
     */
    public function createApplication(): Application
    {
        /** @var Application $app */
        $app = require Application::inferBasePath().'/bootstrap/app.php';
        $app->loadEnvironmentFrom('.env.example');
        $app->make(Kernel::class)->bootstrap();

        return $app;
    }

    /**
     * Begin again with an empty database, and with these settings until the test ends.
     *
     * @param  array<string, string>  $settings
     */
    public function startWith(array $settings): void
    {
        $before = [];
        foreach ($settings as $name => $value) {
            $before[$name] = $_ENV[$name] ?? null;
            $_ENV[$name] = $_SERVER[$name] = $value;
        }
        // It remembers what came from the file, and would read that again.
        Env::enablePutenv();
        $this->refreshApplication();
        $this->withoutMockingConsoleOutput()->artisan('migrate');

        $this->beforeApplicationDestroyed(function () use ($before): void {
            foreach ($before as $name => $value) {
                if ($value === null) {
                    unset($_ENV[$name], $_SERVER[$name]);
                } else {
                    $_ENV[$name] = $_SERVER[$name] = $value;
                }
            }
            Env::enablePutenv();
        });
    }
}
