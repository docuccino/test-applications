<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class StoreBookingRequest extends FormRequest
{
    /** A larger group is a company. */
    private const int LARGE = 20;

    protected function prepareForValidation(): void
    {
        foreach (['email', 'email_again'] as $field) {
            $address = $this->input($field);
            if (is_string($address)) {
                $this->merge([$field => mb_strtolower($address)]);
            }
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        $seats = $this->input('seats');
        $company = is_array($this->input('company')) ? [
            'company.name' => ['required', 'string', 'max:120'],
            'company.staff_from' => ['required', 'integer', 'between:1,100000'],
            'company.staff_to' => ['required', 'integer', 'gte:company.staff_from', 'max:100000'],
        ] : [];

        return [
            'slot_id' => ['required', 'integer'],
            'name' => ['bail', 'required', 'string', 'between:2,80'],
            'email' => ['bail', 'required', 'string', 'email', 'max:254'],
            'email_again' => [Rule::requiredIf($this->filled('email')), 'same:email'],
            'phone' => ['nullable', 'string', 'regex:/^\+[0-9 ]{6,20}$/D'],
            'seats' => ['bail', 'required', 'integer', 'between:1,30'],
            'company' => [is_numeric($seats) && $seats > self::LARGE ? 'required' : 'nullable', 'array'],
            ...$company,
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return ['company.required' => __('A group of more than '.self::LARGE.' needs a company.')];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['email_again' => 'repeated email'];
    }
}
