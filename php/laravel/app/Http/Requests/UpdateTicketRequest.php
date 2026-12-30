<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Priority;
use App\Models\Team;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

/**
 * What was not sent stays as it is.
 */
final class UpdateTicketRequest extends FormRequest
{
    public function authorize(): bool
    {
        return Gate::allows('update', $this->route('ticket'));
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'subject' => ['sometimes', 'required', 'string', 'between:5,150'],
            'body' => ['sometimes', 'required', 'string', 'max:10000'],
            'priority' => ['sometimes', 'bail', 'required', 'integer', Rule::enum(Priority::class)],
            'team_id' => ['nullable', 'integer', Rule::exists(Team::class, 'id')],
            'due_on' => ['nullable', 'date_format:Y-m-d', 'after_or_equal:today'],
        ];
    }
}
