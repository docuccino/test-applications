<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Role;
use App\Models\User;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

final class AssignTicketRequest extends FormRequest
{
    public function authorize(): bool
    {
        return Gate::allows('update', $this->route('ticket'));
    }

    /**
     * A customer has an account too, and gets no tickets to answer.
     *
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return ['user_id' => ['required', 'integer', Rule::exists(User::class, 'id')->whereNot('role', Role::Customer->value)]];
    }
}
