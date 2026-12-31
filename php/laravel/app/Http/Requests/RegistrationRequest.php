<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\User;
use App\Rules\FitsTheHash;
use Closure;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;
use Illuminate\Translation\PotentiallyTranslatedString;
use Illuminate\Validation\Rule;
use Illuminate\Validation\Rules\Password;

final class RegistrationRequest extends FormRequest
{
    private const array RESERVED = ['helpdesk', 'support', 'admin'];

    protected function prepareForValidation(): void
    {
        if (is_string($email = $this->input('email'))) {
            $this->merge(['email' => Str::lower($email)]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        $shared = $this->input('plan') === 'shared';

        return [
            'name' => ['required', 'string', 'max:80'],
            // Deliberate: the usual rule for an address that must be new also tells anybody whether it has an account. A
            // real application answers the same for every address, and says the rest in the mail.
            'email' => ['required', 'string', 'email', 'max:255', Rule::unique(User::class)],
            'password' => ['required', 'string', Password::min(10)->mixedCase()->symbols()->numbers(), new FitsTheHash],
            'handle' => ['required', 'string', 'alpha_num:ascii', 'between:3,20', self::notReserved(...)],
            'born_on' => ['required', 'date_format:Y-m-d', 'before:today'],
            'plan' => ['required', 'string', 'in:personal,shared'],
            'colleague' => [Rule::requiredIf($shared), Rule::prohibitedIf(! $shared), 'string', 'max:80'],
            'interests' => ['nullable', 'list', 'max:3'],
            'interests.*' => ['required', 'string', 'alpha', 'max:40'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return [
            'interests.max' => __('Pick at most :max interests.'),
            'interests.*.required' => __('Interest #:position is empty.'),
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['interests.*' => 'interest'];
    }

    private static function notReserved(string $attribute, mixed $value, Closure $fail): void
    {
        if (is_string($value) && in_array(Str::lower($value), self::RESERVED, true)) {
            /** @var Closure(string, ?string=): PotentiallyTranslatedString $fail */
            $fail('The :attribute is reserved.')->translate();
        }
    }
}
