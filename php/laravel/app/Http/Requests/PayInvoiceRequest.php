<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class PayInvoiceRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return ['token' => ['required', 'string', 'starts_with:tok_', 'ascii', 'max:255']];
    }

    /**
     * What the client calls this payment.
     */
    public function key(): string
    {
        $key = (string) $this->header('Idempotency-Key');
        abort_if($key === '' || strlen($key) > 100, 400, 'Send an Idempotency-Key header of at most 100 characters.');

        return $key;
    }
}
