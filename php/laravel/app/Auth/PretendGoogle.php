<?php

declare(strict_types=1);

namespace App\Auth;

use Laravel\Socialite\Two\GoogleProvider;

/**
 * Stands in for Google on your own machine, as the sandbox does for the card provider.
 *
 * Deliberate: it asks nothing, so everybody is Lee, who is a customer. It is there only while APP_ENV is local and there
 * are no settings for Google. A real application has a test account at the provider. Socialite still checks the state in
 * the session.
 */
final class PretendGoogle extends GoogleProvider
{
    protected function getAuthUrl($state): string
    {
        return $this->redirectUrl.'?'.http_build_query(['code' => 'pretend', 'state' => $state]);
    }

    /**
     * @return array{access_token: string}
     */
    public function getAccessTokenResponse($code): array
    {
        return ['access_token' => 'pretend'];
    }

    /**
     * @return array<string, mixed>
     */
    protected function getUserByToken($token): array
    {
        return ['sub' => '1', 'name' => 'Lee Marsh', 'email' => 'lee@example.com', 'email_verified' => true];
    }
}
