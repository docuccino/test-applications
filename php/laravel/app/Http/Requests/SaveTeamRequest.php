<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Data\TeamSettings;
use App\Models\Team;
use App\Rules\FreeTeamName;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Str;

/**
 * For a team that is there, what was not sent stays as it is.
 */
final class SaveTeamRequest extends FormRequest
{
    public function authorize(): bool
    {
        $team = $this->team();

        return $team === null ? Gate::allows('create', Team::class) : Gate::allows('update', $team);
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'name' => [...$this->team() === null ? [] : ['sometimes'], 'bail', 'required', 'string', 'max:60', new FreeTeamName($this->team())],
            'email' => ['nullable', 'string', 'email', 'max:255'],
            'settings' => ['nullable', 'array'],
            'settings.auto_assign' => ['sometimes', 'boolean'],
            // A team that takes its work by itself has to take some.
            'settings.max_open' => ['integer', 'between:0,500', ...$this->boolean('settings.auto_assign') ? ['required', 'min:1'] : ['sometimes']],
            'settings.signatures' => ['nullable', 'array:email,phone,web'],
            'settings.signatures.*' => ['required', 'string', 'max:500'],
        ];
    }

    /**
     * What was sent, as the columns of a team. The address stays when the name changes, because others have it.
     *
     * @return array<string, mixed>
     */
    public function columns(): array
    {
        /** @var array<string, mixed> $columns */
        $columns = $this->safe()->only(['name', 'email']);
        if ($this->team() === null) {
            $columns['slug'] = Str::slug($this->string('name')->toString());
        }
        if ($this->has('settings') || $this->team() === null) {
            /** @var array<string, string> $signatures */
            $signatures = $this->validated('settings.signatures') ?? [];
            $columns['settings'] = new TeamSettings($this->boolean('settings.auto_assign'), $this->integer('settings.max_open'), $signatures);
        }

        return $columns;
    }

    private function team(): ?Team
    {
        $team = $this->route('team');

        return $team instanceof Team ? $team : null;
    }
}
