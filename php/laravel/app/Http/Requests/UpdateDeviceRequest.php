<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Device;
use App\Models\Storeroom;
use DateTimeImmutable;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

/**
 * What was not sent stays as it is.
 */
final class UpdateDeviceRequest extends FormRequest
{
    /**
     * A client can say how old its copy is. It gets a 412 when somebody else changed the device since.
     */
    protected function prepareForValidation(): void
    {
        $since = (string) $this->header('If-Unmodified-Since');
        $at = DateTimeImmutable::createFromFormat(DateTimeImmutable::RFC7231, $since);
        $device = $this->route('device');

        abort_if($at !== false && $device instanceof Device && $device->updated_at > $at, 412, __('The device changed after :moment.', ['moment' => $since]));
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'name' => ['sometimes', 'required', 'string', 'max:120'],
            'storeroom_id' => ['nullable', 'string', 'ulid', Rule::exists(Storeroom::class, 'id')],
            'purchased_on' => ['nullable', 'date_format:Y-m-d', 'before_or_equal:2099-12-31'],
            'replacement_value' => ['sometimes', 'required', 'decimal:0,2', 'between:0,1000000'],
        ];
    }
}
