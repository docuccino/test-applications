<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Enums\Channel;
use App\Enums\Priority;
use App\Models\Customer;
use App\Models\Tag;
use App\Models\Team;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Validation\Rule;

final class StoreTicketRequest extends FormRequest
{
    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'customer_id' => ['bail', 'required', 'uuid', Rule::exists(Customer::class, 'id')->withoutTrashed()],
            'team_id' => ['nullable', 'integer', Rule::exists(Team::class, 'id')],
            'subject' => ['required', 'string', 'between:5,150'],
            'body' => ['required', 'string', 'max:10000'],
            'priority' => ['bail', 'required', 'integer', Rule::enum(Priority::class)],
            'channel' => ['bail', 'required', 'string', Rule::enum(Channel::class)],
            'due_on' => ['nullable', 'date_format:Y-m-d', 'after_or_equal:today'],
            'tag_ids' => ['nullable', 'list', 'max:10'],
            'tag_ids.*' => ['integer', 'distinct', Rule::exists(Tag::class, 'id')],

            // Whoever phoned is called back, so then we need a number.
            'contact' => ['nullable', 'array:name,phone,email', Rule::requiredIf($this->input('channel') === Channel::Phone->value)],
            'contact.name' => ['required_with:contact', 'string', 'max:100'],
            'contact.phone' => ['required_with:contact', 'string', 'regex:/^\+?[0-9 ]{6,20}\z/'],
            'contact.email' => ['nullable', 'string', 'email', 'max:255'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['customer_id' => 'customer'];
    }
}
