<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;

final class SaveServiceLevelRequest extends FormRequest
{
    public function authorize(): bool
    {
        return Gate::allows('update', $this->route('team'));
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'first_response_minutes' => ['bail', 'required', 'integer', 'min:15', 'max:43200', 'multiple_of:15'],
            'resolution_minutes' => ['bail', 'nullable', 'integer', 'gte:first_response_minutes', 'max:43200'],
            'business_hours' => ['present', 'nullable', 'boolean'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['first_response_minutes' => 'first response'];
    }
}
