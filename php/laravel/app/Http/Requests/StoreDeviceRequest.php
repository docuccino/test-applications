<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\DeviceKind;
use App\Models\Device;
use App\Models\Maker;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class StoreDeviceRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        $serial = $this->input('serial_number');
        $colors = $this->input('colors');
        $this->merge(array_filter([
            'serial_number' => is_string($serial) ? mb_strtoupper($serial) : null,
            'colors' => is_array($colors) ? array_map(fn (mixed $color) => is_string($color) ? mb_strtolower($color) : $color, $colors) : null,
        ]));
    }

    /**
     * No device is older than its maker. So without a maker there is nothing to compare the others with.
     *
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        $maker = Maker::query()->find((int) filter_var($this->input('maker_id'), FILTER_VALIDATE_INT));
        if ($maker === null) {
            return ['maker_id' => ['bail', 'required', 'integer', Rule::exists(Maker::class, 'id')]];
        }
        $kind = $this->input('kind');
        $numbered = is_string($kind) && DeviceKind::tryFrom($kind)?->isNumbered();

        return [
            'maker_id' => ['integer'],
            'serial_number' => ['bail', 'required', 'string', 'regex:/^\d{4}\.[A-Z0-9]{1,8}\z/', Rule::unique(Device::class)],
            'name' => ['required', 'string', 'max:120'],
            'kind' => ['required', 'string', Rule::enum(DeviceKind::class)],
            'height_cm' => ['required', 'numeric', 'between:0.1,2000'],
            'width_cm' => ['required', 'numeric', 'between:0.1,2000'],
            'replacement_value' => ['required', 'decimal:0,2', 'between:0,1000000'],
            'colors' => ['nullable', 'list', 'max:5'],
            'colors.*' => ['string', 'hex_color', 'distinct'],
            'batch' => [$numbered ? 'required' : 'prohibited', 'array:number,of'],
            'batch.number' => ['required_with:batch', 'integer', 'min:1', 'lte:batch.of'],
            'batch.of' => ['required_with:batch', 'integer', 'max:500'],
            'leased_from' => ['filled', 'string', 'max:120'],
            'price' => [Rule::when($this->filled('leased_from'), 'missing'), 'nullable', 'integer'],
            'purchased_on' => ['nullable', 'date_format:Y-m-d', "after:{$maker->founded_on->toDateString()}", 'before_or_equal:today'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return [
            'maker_id.required' => __('The selected maker is unknown.'),
            'maker_id.exists' => __('The selected maker is unknown.'),
            'price.missing' => __('A leased device has no price.'),
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['height_cm' => 'height', 'width_cm' => 'width'];
    }

    /**
     * @return array<string, mixed>
     */
    public function fields(): array
    {
        /** @var array<string, mixed> $form */
        $form = $this->validated();

        return [
            ...array_intersect_key($form, array_flip(['maker_id', 'serial_number', 'name', 'kind', 'replacement_value', 'colors', 'purchased_on'])),
            'dimensions_height_cm' => $this->float('height_cm'),
            'dimensions_width_cm' => $this->float('width_cm'),
        ];
    }
}
