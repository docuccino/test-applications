<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Role;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class ChangeRoleRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'role' => ['required', 'string', Rule::enum(Role::class)->only([Role::Agent, Role::Supervisor, Role::Billing])],
            'admin' => ['nullable', 'boolean'],
        ];
    }

    /**
     * @return array{role: mixed, is_admin?: bool} without `admin`, whoever administers still does
     */
    public function columns(): array
    {
        $right = $this->filled('admin') ? ['is_admin' => $this->boolean('admin')] : [];

        return ['role' => $this->validated('role'), ...$right];
    }
}
