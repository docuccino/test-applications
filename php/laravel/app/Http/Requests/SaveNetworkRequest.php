<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\Attributes\FailOnUnknownFields;
use Illuminate\Foundation\Http\Attributes\StopOnFirstFailure;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

/**
 * A field that is misspelt would be ignored, and the device would not come back to the network. So here it is an error.
 */
#[FailOnUnknownFields]
#[StopOnFirstFailure]
final class SaveNetworkRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'address' => [$this->isMethod('PATCH') ? 'sometimes' : 'required', Rule::anyOf([
                ['string', Rule::in(['automatic'])],
                ['string', 'ip'],
            ])],
            'name_servers' => ['sometimes', 'list', 'max:3'],
            'name_servers.*' => ['required', 'string', 'ip', 'distinct'],
            'vlan' => ['nullable', 'integer:strict', 'between:1,4094'],
        ];
    }
}
