<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\MemberRole;
use App\Enums\Role;
use App\Models\Team;
use App\Models\User;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Validation\Rule;

final class StoreMemberRequest extends FormRequest
{
    public function authorize(): bool
    {
        return Gate::allows('update', $this->route('team'));
    }

    /**
     * A customer has an account too, and is in no team.
     *
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        /** @var Team $team */
        $team = $this->route('team');

        return [
            'user_id' => [
                'bail', 'required', 'integer',
                Rule::exists(User::class, 'id')->whereNot('role', Role::Customer->value),
                Rule::unique('team_user', 'user_id')->where('team_id', $team->id),
            ],
            'role' => ['required', 'string', Rule::enum(MemberRole::class)],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return ['user_id.unique' => 'This user is in the team already.'];
    }
}
