<?php

declare(strict_types=1);

namespace Tests;

use App\Models\User;
use Illuminate\Support\Facades\Cookie;
use Illuminate\Support\Facades\Session;
use Illuminate\Testing\TestResponse;
use Symfony\Component\HttpFoundation\Response;

use function Pest\Laravel\call;

/**
 * Somebody's browser. It keeps the cookies that an answer sets, says which page a request comes from, and shares nothing
 * with another browser.
 */
final class Browser
{
    /** @var array<string, string> */
    public array $cookies = [];

    public function __construct(private readonly string $home = 'http://localhost') {}

    /**
     * The browser of somebody who has just signed in, and maybe gave the password once more.
     */
    public static function of(User $user, bool $confirmed = false): self
    {
        $browser = new self;
        $browser->json('POST', '/auth/session', ['email' => $user->email, 'password' => 'password'])->assertOk();
        if ($confirmed) {
            $browser->json('POST', '/auth/confirm-password', ['password' => 'password'])->assertNoContent();
        }

        return $browser;
    }

    /**
     * @return TestResponse<Response>
     */
    public function get(string $path): TestResponse
    {
        return $this->send('GET', $path, server: ['HTTP_ACCEPT' => 'text/html']);
    }

    /**
     * Send a form of a page.
     *
     * @param  array<string, mixed>  $fields
     * @return TestResponse<Response>
     */
    public function post(string $path, array $fields): TestResponse
    {
        return $this->send('POST', $path, $fields, server: ['HTTP_ACCEPT' => 'text/html']);
    }

    /**
     * @param  array<string, mixed>|null  $body
     * @param  array<string, string>  $headers
     * @return TestResponse<Response>
     */
    public function json(string $method, string $path, ?array $body = null, array $headers = []): TestResponse
    {
        $server = ['HTTP_ACCEPT' => 'application/json', 'CONTENT_TYPE' => 'application/json'];
        foreach ($headers as $name => $value) {
            $server['HTTP_'.strtoupper(str_replace('-', '_', $name))] = $value;
        }

        return $this->send($method, $path, content: $body === null ? null : json_encode($body, JSON_THROW_ON_ERROR), server: $server);
    }

    /**
     * @param  array<string, mixed>  $fields
     * @param  array<string, mixed>  $files
     * @param  array<string, string>  $server
     * @return TestResponse<Response>
     */
    public function send(string $method, string $path, array $fields = [], array $files = [], ?string $content = null, array $server = []): TestResponse
    {
        // Each request is a new one for PHP, but not for a test.
        app()->forgetScopedInstances();
        auth()->forgetGuards();
        auth()->shouldUse('web');
        Session::flush();
        Cookie::flushQueuedCookies();

        $server += ['HTTP_REFERER' => $this->home.'/', 'HTTP_SEC_FETCH_SITE' => 'same-origin'];
        $response = call($method, $this->home.$path, $fields, $this->cookies, $files, $server, $content);
        foreach ($response->headers->getCookies() as $cookie) {
            // Not isCleared(), which knows nothing of the time in a test.
            if ($cookie->getExpiresTime() !== 0 && $cookie->getExpiresTime() <= now()->getTimestamp()) {
                unset($this->cookies[$cookie->getName()]);
            } else {
                $this->cookies[$cookie->getName()] = (string) $cookie->getValue();
            }
        }

        return $response;
    }
}
