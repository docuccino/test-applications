<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Requests\SaveWebhookRequest;
use App\Http\Resources\WebhookResource;
use App\Models\User;
use App\Models\Webhook;
use App\Webhooks\SendWebhook;
use Illuminate\Container\Attributes\CurrentUser;
use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Gate;

/**
 * Everybody has webhooks of their own, and sees no others.
 */
final class WebhookController
{
    private const int MOST = 3;

    public function index(#[CurrentUser] User $user): AnonymousResourceCollection
    {
        return WebhookResource::collection($user->webhooks()->orderBy('id')->get());
    }

    public function store(#[CurrentUser] User $user, SaveWebhookRequest $request): WebhookResource
    {
        return DB::transaction(function () use ($user, $request) {
            // Two requests at once must not both find room for one more.
            User::query()->whereKey($user->id)->lockForUpdate()->first();
            abort_if($user->webhooks()->count() >= self::MOST, 422, 'You can have at most '.self::MOST.' webhooks.');

            return new WebhookResource($user->webhooks()->create($request->columns()));
        });
    }

    public function update(SaveWebhookRequest $request, Webhook $webhook): WebhookResource
    {
        $webhook->update($request->columns());

        return new WebhookResource($webhook);
    }

    public function destroy(Webhook $webhook): Response
    {
        Gate::authorize('manage', $webhook);
        $webhook->delete();

        return response()->noContent();
    }

    /**
     * Send the first event of a webhook now, to see whether it arrives.
     */
    public function test(Webhook $webhook, SendWebhook $send): JsonResponse
    {
        Gate::authorize('manage', $webhook);
        $event = $webhook->events->firstOrFail();
        try {
            $status = $send($webhook, $event);
        } catch (ConnectionException $e) {
            report($e);
            abort(502, 'The address of the webhook did not answer. Check it, or try again later.');
        }

        return response()->json([
            'webhook_id' => $webhook->id,
            'event' => $event,
            'status' => $status,
            'delivered' => $status >= 200 && $status < 300,
        ]);
    }
}
