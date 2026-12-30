<?php

declare(strict_types=1);

namespace App\Webhooks;

use App\Enums\WebhookEvent;
use App\Models\Webhook;
use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\Factory;

/**
 * Tells another application what happened here.
 */
final readonly class SendWebhook
{
    public function __construct(private Factory $http) {}

    /**
     * It follows no redirect, which could lead somewhere that was never checked.
     *
     * @return int the status of the answer
     *
     * @throws ConnectionException when there is no answer
     */
    public function __invoke(Webhook $webhook, WebhookEvent $event): int
    {
        $body = (string) json_encode(['event' => $event, 'sent_at' => now()]);
        $answer = $this->http
            ->setHandler(new PublicAddress)
            ->withoutRedirecting()
            ->connectTimeout(5)
            ->timeout(10)
            ->withHeaders($webhook->headers ?? [])
            ->withUserAgent(config()->string('helpdesk.webhook_user_agent'))
            ->withHeader('X-Webhook-Signature', Signature::of($webhook->secret, now()->getTimestamp(), $body))
            ->withBody($body)
            ->post($webhook->url);

        if ($answer->successful()) {
            $webhook->forceFill(['last_delivered_at' => now()])->save();
        }

        return $answer->status();
    }
}
