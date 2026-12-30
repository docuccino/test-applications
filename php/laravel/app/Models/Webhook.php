<?php

declare(strict_types=1);

namespace App\Models;

use App\Enums\WebhookEvent;
use Carbon\CarbonImmutable;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Casts\AsEnumCollection;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Collection;

/**
 * An address of another application, which wants to know what happens here.
 *
 * @property int $id
 * @property int $user_id
 * @property string $url
 * @property string $secret what we sign with, so it cannot be a hash
 * @property Collection<int, WebhookEvent> $events
 * @property array<string, string>|null $headers
 * @property bool $active
 * @property CarbonImmutable|null $last_delivered_at
 * @property CarbonImmutable $created_at
 * @property CarbonImmutable $updated_at
 */
#[Fillable(['url', 'secret', 'events', 'headers', 'active'])]
#[Hidden(['secret'])]
class Webhook extends Model
{
    /**
     * @return array<string, string>
     */
    protected function casts(): array
    {
        return [
            'secret' => 'encrypted',
            'events' => AsEnumCollection::of(WebhookEvent::class),
            'headers' => 'array',
            'active' => 'boolean',
            'last_delivered_at' => 'immutable_datetime',
            'created_at' => 'immutable_datetime',
            'updated_at' => 'immutable_datetime',
        ];
    }
}
