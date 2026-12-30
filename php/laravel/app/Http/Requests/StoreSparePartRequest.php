<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\SparePart;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;
use Illuminate\Validation\Rules\File;

final class StoreSparePartRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'number' => ['bail', 'required', Rule::string()->uppercase()->alphaDash(ascii: true)->between(3, 20), Rule::unique(SparePart::class)],
            'name' => ['required', Rule::string()->max(100)],
            'price' => ['required', Rule::numeric()->decimal(0, 2)->between(0, 99999)],
            'purchase_price' => ['required', Rule::numeric()->decimal(0, 2)->min(0)->lessThanOrEqualTo('price')],
            'ordered_from' => ['bail', 'nullable', 'string', 'max:255', Rule::email()->rfcCompliant(strict: true)],
            'sold_until' => ['bail', 'nullable', 'string', Rule::date()->format('Y-m-d')->afterToday()],
            'drawing' => ['nullable', File::types(['pdf'])->max('2mb')],
        ];
    }
}
