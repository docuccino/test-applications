<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Maker;
use Illuminate\Container\Attributes\RouteParameter;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;

/**
 * What was not sent stays as it is.
 */
final class UpdateMakerRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        if (is_string($this->input('country'))) {
            $this->merge(['country' => Str::upper($this->input('country'))]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(#[RouteParameter('maker')] Maker $maker): array
    {
        return [
            'name' => ['sometimes', 'required', 'string', 'max:120'],
            'country' => ['sometimes', 'required', 'string', 'regex:/^[A-Z]{2}$/D'],
            'website' => ['nullable', 'string', 'url:https', 'max:255'],
            'closed_on' => ['nullable', 'date_format:Y-m-d', 'after:'.$maker->founded_on->toDateString(), 'before_or_equal:today'],
        ];
    }
}
