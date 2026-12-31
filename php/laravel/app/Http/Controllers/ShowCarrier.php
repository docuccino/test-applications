<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Support\LenientQuery;
use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Http;

final class ShowCarrier
{
    /**
     * Pass on what the network carrier says about its lines, whatever its status is.
     */
    public function __invoke(Request $request): Response
    {
        try {
            $answer = Http::baseUrl(config()->string('helpdesk.carrier_url'))
                ->connectTimeout(2)
                ->timeout(5)
                ->withoutRedirecting()
                ->get('lines', ['region' => (new LenientQuery($request))->text('region')]);
        } catch (ConnectionException) {
            abort(502, 'The carrier did not answer. Try again in a few minutes.');
        }

        // Only this comes along. The other headers of the carrier are about its own connection.
        return response($answer->body(), $answer->status(), [
            'Content-Type' => $answer->header('Content-Type') ?: 'text/plain; charset=utf-8',
            'X-Accel-Buffering' => 'no',
        ]);
    }
}
