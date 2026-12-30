<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\PaymentEvent;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class PaymentEventRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'id' => ['required', 'string', 'max:80'],
            'type' => ['required', 'string', Rule::enum(PaymentEvent::class)],
            'invoice' => ['required', 'string'],
            'key' => [Rule::requiredIf($this->input('type') === PaymentEvent::Failed->value), 'nullable', 'string', 'max:200'],
        ];
    }
}
