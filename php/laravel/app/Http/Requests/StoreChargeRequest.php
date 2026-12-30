<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class StoreChargeRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'amount' => ['bail', 'required', 'integer', 'min:1'],
            'reference' => ['bail', 'required', 'string', 'max:100', 'regex:/^[A-Z]+-[A-Z0-9]+\z/'],
        ];
    }
}
