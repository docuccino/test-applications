<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\BinaryFileResponse;

final class FloorPlanController
{
    /**
     * The plan of a floor. It ships with the application. A client that asks for bytes gets it as a download.
     */
    public function show(Request $request, string $floor): BinaryFileResponse
    {
        $file = resource_path("floors/{$floor}.svg");
        abort_unless(ctype_digit($floor) && is_file($file), 404);

        return $request->prefers(['image/svg+xml', 'application/octet-stream']) === 'application/octet-stream'
            ? response()->download($file, "floor-{$floor}.svg")
            : response()->file($file, ['Content-Type' => 'image/svg+xml']);
    }
}
