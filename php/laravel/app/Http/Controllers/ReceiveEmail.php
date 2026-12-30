<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Actions\OpenTicket;
use App\Enums\Channel;
use App\Enums\Priority;
use App\Http\Requests\InboundEmailRequest;
use App\Models\Customer;
use App\Models\Ticket;
use Illuminate\Database\UniqueConstraintViolationException;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;

/**
 * Turns an email into a ticket, for the mail server.
 */
final readonly class ReceiveEmail
{
    public function __construct(private OpenTicket $open) {}

    /**
     * A mail server sends a mail again when it did not hear us, so that gets the reference of the first time. Spam is
     * thrown away without a word.
     */
    public function __invoke(InboundEmailRequest $request): JsonResponse|Response
    {
        if ($request->float('spam_score') > 5) {
            return response()->noContent();
        }

        $from = $request->string('from')->toString();
        $customer = Customer::query()->where('email', $from)->first();
        abort_if($customer === null, 422, "Nobody here goes by {$from}.");

        $mail = $request->string('message_id')->toString();
        try {
            $ticket = $this->known($mail) ?? ($this->open)([
                'customer_id' => $customer->id,
                'message_id' => $mail,
                'subject' => $request->string('subject')->toString(),
                'body' => $request->string('text')->toString(),
                'priority' => Priority::Normal,
                'channel' => Channel::Email,
            ]);
        } catch (UniqueConstraintViolationException $e) {
            // The same mail came twice at once, and the other one was first.
            $ticket = $this->known($mail) ?? throw $e;
        }

        return response()->json(['reference' => $ticket->reference], 202);
    }

    /**
     * A deleted ticket counts too. Its mail is no new question.
     */
    private function known(string $mail): ?Ticket
    {
        return Ticket::withTrashed()->where('message_id', $mail)->first();
    }
}
