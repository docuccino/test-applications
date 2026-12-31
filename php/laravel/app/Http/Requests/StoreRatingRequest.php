<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class StoreRatingRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'score' => ['required', 'integer', 'between:1,5'],
            'remark' => ['nullable', Rule::requiredIf((int) filter_var($this->input('score'), FILTER_VALIDATE_INT) <= 2), 'string', 'max:1000'],
        ];
    }
}
