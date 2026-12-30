<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

/**
 * The form of the contact page. A browser goes back to the page, with the errors and what was typed.
 */
final class ContactRequest extends FormRequest
{
    protected $redirectRoute = 'contact';

    /**
     * @return array<string, list<string>>
     */
    public function rules(): array
    {
        return [
            'email' => ['required', 'string', 'email', 'max:255'],
            'message' => ['required', 'string', 'max:2000'],
        ];
    }
}
