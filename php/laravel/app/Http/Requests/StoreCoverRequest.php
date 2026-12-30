<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Auth\Access\Response;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;

final class StoreCoverRequest extends FormRequest
{
    public function authorize(): Response
    {
        return Gate::inspect('update', $this->route('article'));
    }

    /**
     * @return array<string, list<string>>
     */
    public function rules(): array
    {
        return [
            'image' => ['bail', 'required', 'file', 'image', 'max:4096'],
            'alt' => ['required', 'string', 'max:200'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['alt' => 'description'];
    }
}
