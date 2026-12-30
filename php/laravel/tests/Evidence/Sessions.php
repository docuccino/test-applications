<?php

declare(strict_types=1);

namespace Tests\Evidence;

use Illuminate\Auth\SessionGuard;
use Symfony\Component\HttpFoundation\Response;

/**
 * The cookies that the application gave, and who is signed in with them. The recording only says whose they are.
 */
final class Sessions
{
    /** @var list<array{user: int|string|null, waits: bool, cookies: array<string, string>, at: int}> The newest last. */
    private array $all = [];

    /**
     * Keep the cookies of an answer, right after it.
     *
     * @param  array<string, string>  $sent
     */
    public function keep(Response $response, array $sent): void
    {
        $given = $response->headers->getCookies();
        if ($given === [] || ! request()->hasSession()) {
            return;
        }
        foreach ($given as $cookie) {
            $sent[$cookie->getName()] = (string) $cookie->getValue();
            if ($cookie->getExpiresTime() !== 0 && $cookie->getExpiresTime() <= now()->getTimestamp()) {
                unset($sent[$cookie->getName()]);
            }
        }
        $guard = auth('web');
        assert($guard instanceof SessionGuard);
        $session = request()->session();
        $user = $session->get($guard->getName());
        $this->all[] = [
            'user' => is_int($user) || is_string($user) ? $user : null,
            'waits' => $session->has('sign_in.waiting'),
            'cookies' => $sent,
            'at' => now()->getTimestamp(),
        ];
    }

    /**
     * The newest cookies of somebody, or of a guest.
     *
     * @return array{user: int|string|null, waits: bool, cookies: array<string, string>, at: int}|null
     */
    public function of(?int $user, bool $waits = false): ?array
    {
        return array_last(array_filter($this->all, fn (array $session) => $session['user'] === $user && ($session['waits'] || ! $waits)));
    }
}
