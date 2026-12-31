<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Device;
use App\Rules\CarrierCode;
use Closure;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Translation\PotentiallyTranslatedString;
use Illuminate\Validation\Rule;

final class StoreLoanRequest extends FormRequest
{
    /**
     * A device that is in service stays here.
     *
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'device_id' => ['bail', 'required', 'string', 'uuid', Rule::exists(Device::class, 'id')->where('in_service', false)],
            'borrower' => ['required', 'string', 'between:3,120', function (string $attribute, mixed $value, Closure $fail): void {
                if (is_string($value) && strtolower($value) === 'private') {
                    /** @var Closure(string, ?string=): PotentiallyTranslatedString $fail */
                    $fail('The :attribute must be an organization.')->translate();
                }
            }],
            'contact' => ['required', 'string', 'email', 'lowercase', 'doesnt_end_with:@mail.example.com,@webmail.example.com'],
            'courier_code' => ['required', 'string', 'uppercase', 'alpha_num:ascii', 'max:40', new CarrierCode('VAN')],
            'box_number' => ['required', 'digits:6', 'not_regex:/^0/'],
            'seal' => ['nullable', 'digits_between:4,8', 'ends_with:0,5'],
            'starts_on' => ['required', 'date_format:Y-m-d', 'after_or_equal:today'],
            'due_on' => ['required', 'date_format:Y-m-d', 'after:starts_on', 'before:2028-01-01'],
            'inspect_on' => ['nullable', 'date', 'date_equals:starts_on'],
            'insurance' => ['required', 'integer', 'min_digits:4', 'max_digits:9'],
            'excess' => ['nullable', 'integer', 'lte:insurance', 'multiple_of:100'],
            'terms' => ['accepted'],
            'resale' => ['declined'],
            'handling' => ['nullable', 'list', 'contains:padded', 'doesnt_contain:fold'],
            'handling.*' => ['string', 'max:40'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return ['device_id.exists' => __('That device cannot leave the helpdesk.')];
    }
}
