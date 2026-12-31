<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class StoreUploadRequest extends FormRequest
{
    /**
     * @return array<string, list<string>>
     */
    public function rules(): array
    {
        return [
            'name' => ['required', 'string', 'max:120', 'regex:/^[\w. -]+$/D', 'ends_with:.tif,.mp4'],
            'type' => ['required', 'string', 'in:image/tiff,video/mp4'],
        ];
    }
}
