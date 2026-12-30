<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Tag;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

final class StoreTagRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        if (is_string($name = $this->input('name'))) {
            $this->merge(['name' => Str::lower($name)]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'name' => ['bail', 'required', 'string', 'max:30', 'alpha_dash', Rule::notIn(['all', 'none']), Rule::unique(Tag::class)],
            'color' => ['bail', 'required', 'string', 'regex:/^#[0-9a-f]{6}\z/i'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return ['color.regex' => 'The :attribute field is invalid.'];
    }
}
