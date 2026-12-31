<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\WorkOrderState;
use App\Enums\WorkPlace;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class SearchWorkOrdersRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'states' => ['sometimes', 'list', 'max:4'],
            'states.*' => ['required', Rule::enum(WorkOrderState::class), 'distinct'],
            'way' => ['sometimes', Rule::enum(WorkPlace::class)],
            'price_from' => ['sometimes', 'integer:strict', 'min:0'],
            // Without the other price, "gt" would refuse every number.
            'price_to' => ['sometimes', 'integer:strict', 'min:0', Rule::when($this->has('price_from'), 'gt:price_from')],
        ];
    }
}
