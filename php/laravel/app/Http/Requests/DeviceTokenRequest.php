<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Scope;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

final class DeviceTokenRequest extends FormRequest
{
    protected function prepareForValidation(): void
    {
        if (is_string($email = $this->input('email'))) {
            $this->merge(['email' => Str::lower($email)]);
        }
    }

    /**
     * A device of the portal has no business with the tickets of the helpdesk, so its token cannot ask for them.
     *
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        $scopes = Rule::enum(Scope::class)->only([Scope::Account, Scope::Bookings, Scope::DevicesRead, Scope::DevicesWrite, Scope::Loans, Scope::Questions]);

        return [
            'email' => ['required', 'string', 'email', 'max:255'],
            'password' => ['required', 'string'],
            'code' => ['nullable', 'string', 'max:40'],
            'device_name' => ['required', 'string', 'max:40'],
            'scopes' => ['nullable', 'list', 'max:20'],
            'scopes.*' => ['required', $scopes],
        ];
    }

    /**
     * Without scopes the token may only read devices, and with an empty list it may do nothing.
     *
     * @return list<string>
     */
    public function scopes(): array
    {
        /** @var list<string>|null $scopes */
        $scopes = $this->validated('scopes');
        $scopes = array_unique($scopes ?? [Scope::DevicesRead->value]);
        sort($scopes);

        return $scopes;
    }
}
