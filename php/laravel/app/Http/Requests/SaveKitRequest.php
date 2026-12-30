<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Device;
use Closure;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;
use Illuminate\Validation\Validator;

/**
 * The devices of a course by their ids, each with its place.
 */
final class SaveKitRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'devices' => ['present', 'array', 'max:40', function (string $field, mixed $devices, Closure $fail): void {
                if (is_array($devices) && ! array_all($devices, fn (mixed $place, int|string $id) => Str::isUuid($id) && is_array($place))) {
                    $fail('The devices must be listed by their keys.');
                }
            }],
            'devices.*.position' => ['required', 'integer', 'min:1', 'max:1000'],
            'devices.*.instructions' => ['nullable', 'string', 'max:400'],
        ];
    }

    /**
     * What can only be said of all of them together, once each of them is right.
     *
     * @return list<callable(Validator): void>
     */
    public function after(): array
    {
        return [function (Validator $validator): void {
            if ($validator->errors()->isNotEmpty()) {
                return;
            }
            $places = $this->places();
            if (count(array_unique(array_column($places, 'position'))) < count($places)) {
                $validator->errors()->add('devices', 'Two devices cannot have the same position.');
            }
            if (Device::query()->whereKey(array_keys($places))->count() < count($places)) {
                $validator->errors()->add('devices', 'One of the devices does not exist.');
            }
        }];
    }

    /**
     * @return array<string, array{position: int, instructions: string|null}>
     */
    public function places(): array
    {
        $places = [];
        /** @var array<string, array{position: int|numeric-string, instructions?: string|null}> $devices */
        $devices = $this->input('devices');
        foreach ($devices as $id => $place) {
            $places[strtolower($id)] = ['position' => (int) $place['position'], 'instructions' => $place['instructions'] ?? null];
        }

        return $places;
    }
}
