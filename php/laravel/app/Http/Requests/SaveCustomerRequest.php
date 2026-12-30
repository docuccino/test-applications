<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Plan;
use App\Models\Customer;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

/**
 * The whole customer, sent to store one and to replace one.
 */
final class SaveCustomerRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        $email = $this->input('email');
        if (is_string($email)) {
            $this->merge(['email' => Str::lower($email)]);
        }
        $address = $this->input('address');
        if (is_array($address) && is_string($address['country'] ?? null)) {
            $this->merge(['address' => [...$address, 'country' => Str::upper($address['country'])]]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        $dutch = $this->input('address.country') === 'NL';

        return [
            'name' => ['required', 'string', 'between:2,120'],
            'email' => ['bail', 'required', 'string', 'email', 'max:255', Rule::unique(Customer::class)->ignore($this->route('customer'))],
            'phone' => ['nullable', 'string', 'regex:/^\+[1-9][0-9]{6,14}\z/'],
            'website' => ['nullable', 'string', 'url:http,https', 'max:255'],
            'plan' => ['required', 'string', Rule::enum(Plan::class)],
            'credit_limit' => ['bail', 'nullable', 'decimal:0,2', 'between:0,100000'],
            'customer_since' => ['bail', 'nullable', 'date_format:Y-m-d', 'before_or_equal:today'],
            'address' => ['required', 'array'],
            'address.line1' => ['required', 'string', 'max:120'],
            'address.line2' => ['nullable', 'string', 'max:120'],
            'address.city' => ['required', 'string', 'max:80'],
            'address.postal_code' => ['required', 'string', 'max:12', ...$dutch ? ['regex:/^[0-9]{4} ?[A-Z]{2}\z/'] : []],
            'address.country' => ['required', 'string', 'size:2', 'alpha:ascii'],
            'notes' => ['nullable', 'string', 'max:2000'],
        ];
    }

    /**
     * What was sent, as the columns of a customer. What was not sent is empty from now on. Only the notes stay: no
     * answer shows them, so whoever sends a customer back cannot know that there are any.
     *
     * @return array<string, mixed>
     */
    public function columns(): array
    {
        $columns = [];
        foreach (['name', 'email', 'phone', 'website', 'plan', 'customer_since'] as $field) {
            $columns[$field] = $this->validated($field);
        }
        foreach (['line1', 'line2', 'city', 'postal_code', 'country'] as $field) {
            $columns['address_'.$field] = $this->validated('address.'.$field);
        }
        $columns['credit_limit'] = $this->validated('credit_limit') ?? 0;
        if ($this->has('notes')) {
            $columns['internal_notes'] = $this->validated('notes');
        }

        return $columns;
    }
}
