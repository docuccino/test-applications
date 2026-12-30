<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;
use Illuminate\JsonSchema\JsonSchema;
use Illuminate\Support\Facades\File;

/**
 * The devices are built from the same schema, so the rules come from it too.
 */
final class SelfTestRequest extends FormRequest
{
    /**
     * @return array<string, array<int, mixed>>
     */
    public function rules(): array
    {
        /** @var array<string, mixed> $schema */
        $schema = File::json(resource_path('schemas/self-test.json'), JSON_THROW_ON_ERROR);

        return JsonSchema::rules($schema);
    }
}
