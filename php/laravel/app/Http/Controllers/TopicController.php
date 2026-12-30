<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Http\Resources\TopicResource;
use App\Models\Topic;

final class TopicController
{
    public function show(Topic $topic): TopicResource
    {
        return new TopicResource($topic->load('devices', 'courses'));
    }
}
