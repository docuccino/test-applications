<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class StorePhotoRequest extends FormRequest
{
    /**
     * @return array<string, list<string>>
     */
    public function rules(): array
    {
        return [
            'photo' => ['bail', 'required', 'file', 'image', 'max:2048'],
            'details' => ['nullable', 'list', 'max:3'],
            'details.*' => ['file', 'extensions:jpg,png'],
            'notes' => ['nullable', 'file', 'extensions:txt,md', 'max:16'],
            'caption' => ['nullable', 'string', 'max:140'],
        ];
    }
}
