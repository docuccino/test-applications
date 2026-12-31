<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Role;
use App\Enums\WorkOrderState;
use App\Models\User;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class UpdateWorkOrderRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'state' => ['sometimes', Rule::enum(WorkOrderState::class)->except(WorkOrderState::Waiting)],
            'technician_id' => [
                'sometimes', 'nullable', 'integer:strict',
                Rule::exists(User::class, 'id')->where('role', Role::Technician->value)->whereNull('suspended_at'),
            ],
        ];
    }
}
