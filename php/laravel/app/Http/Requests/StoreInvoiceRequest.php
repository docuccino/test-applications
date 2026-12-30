<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Customer;
use App\Models\Invoice;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

final class StoreInvoiceRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        $currency = $this->input('currency');
        if (is_string($currency)) {
            $this->merge(['currency' => Str::upper($currency)]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'customer_id' => ['bail', 'required', 'string', Rule::exists(Customer::class, 'id')->withoutTrashed()],
            'number' => ['bail', 'required', 'string', 'regex:/^[0-9]{4}-[0-9]{4}\z/', Rule::unique(Invoice::class)],
            'currency' => ['required', 'string', 'in:EUR,USD,GBP'],
            'issued_on' => ['bail', 'required', 'date'],
            'due_on' => ['bail', 'required', 'date', 'after:issued_on'],
            'lines' => ['bail', 'required', 'list', 'max:50'],
            'lines.*' => ['array'],
            'lines.*.description' => ['required', 'string', 'max:200'],
            'lines.*.quantity' => ['bail', 'required', 'integer', 'between:1,1000'],
            'lines.*.unit_price' => ['bail', 'required', 'decimal:2', 'between:0,100000'],
        ];
    }
}
