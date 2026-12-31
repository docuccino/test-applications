<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Accessory;
use App\Enums\Courier;
use App\Enums\WorkPlace;
use App\Models\SparePart;
use App\Rules\WithinPriceLimit;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

/**
 * What a repair needs depends on where it is done and on who pays for it.
 */
final class StoreWorkOrderRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'way' => ['required', Rule::enum(WorkPlace::class)],
            'courier' => ['required_if:way,sent_away', 'prohibited_unless:way,sent_away', Rule::enum(Courier::class)],
            // Our form always has a date in it. Without a courier it means nothing.
            'collect_on' => ['exclude_unless:way,sent_away', 'required', 'date_format:Y-m-d', 'after_or_equal:today'],
            // No courier takes a battery that is broken.
            'battery_removed' => ['accepted_if:way,sent_away'],
            'warranty' => ['required', 'boolean:strict'],
            'warranty_number' => ['required_if_accepted:warranty', 'prohibited_if_declined:warranty', 'string', 'alpha_dash:ascii', 'max:20'],
            'price_limit' => ['required_if_declined:warranty', 'prohibited_if_accepted:warranty', 'integer:strict', 'between:1,1000000'],
            'contact' => ['required', Rule::arrayKeys('email', 'phone')],
            'contact.email' => ['required_without:contact.phone', 'string', 'email', 'max:255'],
            'contact.phone' => ['required_without:contact.email', 'string', 'regex:/^\+[0-9]{8,15}$/D'],
            'accessories' => ['sometimes', 'list', 'max:4'],
            'accessories.*' => ['required', Rule::enum(Accessory::class), 'distinct'],
            'parts' => ['bail', 'sometimes', 'list', 'max:20', new WithinPriceLimit],
            'parts.*' => ['required', 'array:number,quantity'],
            'parts.*.number' => ['bail', 'required', 'string', 'max:20', 'distinct', Rule::exists(SparePart::class, 'number')],
            'parts.*.quantity' => ['required', 'integer:strict', 'between:1,99'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return ['battery_removed.accepted_if' => 'Take the battery out before you send the device away.'];
    }
}
