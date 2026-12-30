<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Enums\Component;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Queue;
use Illuminate\Support\Facades\Storage;

final class StatusController
{
    public function index(): JsonResponse
    {
        $status = [];
        foreach (Component::cases() as $component) {
            $status[$component->value] = $this->works($component) ? 'up' : 'down';
        }

        return response()->json($status);
    }

    /**
     * The storage answers a load balancer, which reads text.
     */
    public function show(Component $component): JsonResponse|Response
    {
        $healthy = $this->works($component);

        return match ($component) {
            Component::Database => response()->json(['component' => $component, 'healthy' => $healthy]),
            Component::Queue => response()->json(['component' => $component, 'healthy' => $healthy, 'waiting' => $healthy ? Queue::size() : 0]),
            Component::Storage => response('storage '.($healthy ? 'ok' : 'down'))->header('Content-Type', 'text/plain'),
        };
    }

    /**
     * Why a part does not work is for the log. Anybody can read this answer.
     */
    private function works(Component $component): bool
    {
        return (bool) rescue(fn () => match ($component) {
            Component::Database => DB::select('select 1') !== [],
            Component::Queue => Queue::size() >= 0,
            Component::Storage => is_writable(Storage::path('')),
        }, false);
    }
}
