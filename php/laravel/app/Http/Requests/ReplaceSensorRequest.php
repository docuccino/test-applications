<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Rules\WritableJson;
use Illuminate\Foundation\Http\FormRequest;

final class ReplaceSensorRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'address' => ['required', 'string', 'ip'],
            'gateway' => ['required', 'string', 'ipv4', 'different:address'],
            'fallback' => ['nullable', 'string', 'ipv6'],
            'mac' => ['required', 'string', 'mac_address'],
            'calibration' => ['required', 'string', 'base64', 'max:4096'],
            'firmware' => ['nullable', 'string', 'uuid:7'],
            'extra' => ['bail', 'nullable', 'string', 'json', 'max:4096', new WritableJson],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['mac' => 'MAC address'];
    }

    public function calibration(): string
    {
        return (string) base64_decode($this->string('calibration')->toString(), true);
    }

    /**
     * What this kind of sensor says about itself.
     */
    public function extra(): mixed
    {
        return $this->filled('extra') ? json_decode($this->string('extra')->toString(), true) : null;
    }
}
