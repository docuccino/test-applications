<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class StoreroomSettingsRequest extends FormRequest
{
    /**
     * @return array<string, list<string>>
     */
    public function rules(): array
    {
        return [
            'settings' => ['nullable', 'array:shutters,alarm', 'required_array_keys:alarm'],
            'lux' => ['required', 'integer:strict', 'between:10,300'],
            'staffed_only' => ['nullable', 'boolean'],
            'label' => ['nullable', 'string', 'max:20'],
            'fan_speed' => ['nullable', 'numeric', 'min:0'],
        ];
    }

    /**
     * What makes no sense under `settings` was refused, and beside it only what is named here counts.
     *
     * @return array<array-key, mixed>
     */
    public function settings(): array
    {
        $beside = array_filter($this->safe()->except('settings'), fn (mixed $value) => $value !== null);

        return [...$this->array('settings'), ...$beside];
    }
}
