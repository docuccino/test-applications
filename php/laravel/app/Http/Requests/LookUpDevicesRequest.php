<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class LookUpDevicesRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'terms' => ['nullable', 'list', 'max:20'],
            'terms.*' => ['string', 'max:120'],
            'per_page' => ['nullable', 'integer'],
            'cursor' => ['nullable', 'string'],
        ];
    }
}
