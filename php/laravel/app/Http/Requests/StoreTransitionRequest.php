<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\TicketStatus;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

final class StoreTransitionRequest extends FormRequest
{
    public function authorize(): bool
    {
        return Gate::allows('update', $this->route('ticket'));
    }

    /**
     * Closing a ticket needs a reason.
     *
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        $closes = $this->input('status') === TicketStatus::Closed->value;

        return [
            'status' => ['required', 'string', Rule::enum(TicketStatus::class)],
            'reason' => [...$closes ? ['required', 'min:10'] : ['nullable'], 'string', 'max:500'],
        ];
    }

    public function status(): TicketStatus
    {
        return TicketStatus::from($this->string('status')->toString());
    }

    public function reason(): ?string
    {
        $reason = $this->string('reason')->toString();

        return $reason === '' ? null : $reason;
    }
}
