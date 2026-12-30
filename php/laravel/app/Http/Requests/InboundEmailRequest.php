<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * An email, as our mail server hands it over.
 */
final class InboundEmailRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        if (is_string($this->input('from'))) {
            $this->merge(['from' => $this->string('from')->lower()->toString()]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'message_id' => ['bail', 'required', 'string', 'uuid'],
            'from' => ['bail', 'required', 'string', 'email'],
            'subject' => ['required', 'string', 'max:150'],
            'text' => ['required', 'string'],
            'received_at' => ['required', 'date'],
            'sender_ip' => ['required', 'ip'],
            'spam_score' => ['nullable', 'numeric', 'between:0,10'],
        ];
    }
}
