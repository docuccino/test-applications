<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Http\UploadedFile;

final class StoreAttachmentsRequest extends FormRequest
{
    /**
     * One file may come as `files`. More of them have to be `files[]`, because of fields with the same name PHP keeps
     * only the last.
     *
     * @return array<array-key, mixed>
     */
    public function validationData(): array
    {
        $files = $this->file('files');

        return [...$this->all(), 'files' => $files instanceof UploadedFile ? [$files] : $files];
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'files' => ['required', 'list', 'max:5'],
            'files.*' => ['file', 'mimes:pdf,png,jpg,txt', 'max:5120'],
            'note' => ['nullable', 'string', 'max:200'],
        ];
    }

    /**
     * @return list<UploadedFile>
     */
    public function uploads(): array
    {
        /** @var list<UploadedFile> $files */
        $files = $this->validated('files');

        return $files;
    }
}
