<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;

/**
 * What was not sent stays as it is.
 */
final class UpdateCommentRequest extends FormRequest
{
    public function authorize(): bool
    {
        return Gate::allows('update', $this->route('comment'));
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'body' => ['sometimes', 'required', 'string', 'max:5000'],
            'internal' => ['sometimes', 'boolean'],
        ];
    }
}
