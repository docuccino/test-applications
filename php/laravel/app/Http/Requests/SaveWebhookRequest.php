<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\WebhookEvent;
use App\Rules\PublicUrl;
use Closure;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

/**
 * The whole webhook, sent to store one and to replace one.
 */
final class SaveWebhookRequest extends FormRequest
{
    public function authorize(): bool
    {
        $webhook = $this->route('webhook');
        if ($webhook !== null) {
            Gate::authorize('manage', $webhook);
        }

        return true;
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'url' => ['bail', 'required', 'string', 'url:https', 'max:255', new PublicUrl],
            'secret' => ['required', 'string', 'between:16,64'],
            'events' => ['required', 'list'],
            'events.*' => ['distinct', 'string', Rule::enum(WebhookEvent::class)],
            'headers' => ['nullable', 'array', 'max:5', self::ownHeaders(...)],
            'headers.*' => ['bail', 'required', 'string', 'max:200', 'regex:/^[ -~]*\z/'],
            'active' => ['nullable', 'boolean'],
        ];
    }

    /**
     * @return array<string, mixed>
     */
    public function columns(): array
    {
        $headers = $this->validated('headers');

        return [
            'url' => $this->validated('url'),
            'secret' => $this->validated('secret'),
            'events' => $this->validated('events'),
            'headers' => $headers === [] ? null : $headers,
            'active' => $this->validated('active') === null || $this->boolean('active'),
        ];
    }

    /**
     * People cannot set a header that means something to HTTP, or to us.
     */
    private static function ownHeaders(string $attribute, mixed $headers, Closure $fail): void
    {
        foreach (array_keys(is_array($headers) ? $headers : []) as $name) {
            if (preg_match('/^X-[A-Za-z0-9-]+\z/', (string) $name) !== 1 || Str::startsWith(Str::lower($name), 'x-webhook-')) {
                $fail('The :attribute may only have names of your own that start with X-.');

                return;
            }
        }
    }
}
