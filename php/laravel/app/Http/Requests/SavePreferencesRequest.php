<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class SavePreferencesRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'language' => ['required', 'string', 'in:en,nl'],
            'contrast' => ['nullable', 'string', 'in:normal,high'],
        ];
    }
}
