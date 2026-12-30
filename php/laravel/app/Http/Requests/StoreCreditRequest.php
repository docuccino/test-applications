<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class StoreCreditRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'holder' => ['required', 'string', 'max:60'],
            'balance' => ['bail', 'nullable', 'integer', 'between:0,50000'],
            'expires_on' => ['bail', 'required', 'date', 'after_or_equal:today', 'before_or_equal:2036-12-31'],
        ];
    }
}
