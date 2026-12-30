<?php

declare(strict_types=1);

namespace App\Http\Requests;

use Illuminate\Foundation\Http\FormRequest;

final class StoreFeedbackRequest extends FormRequest
{
    /**
     * @return array<string, list<string>>
     */
    public function rules(): array
    {
        $isForm = is_array($this->input('course', []));

        return [
            'name' => ['nullable', 'string', 'max:80'],
            'score' => ['bail', 'required', 'integer', 'between:1,10'],
            'liked' => ['nullable', 'list', 'max:20'],
            'liked.*' => ['string', 'max:80'],
            'course' => ['nullable', 'array'],
            // What is not an object has one error, and not one for each of its fields.
            ...$isForm ? ['course.on' => ['required', 'date'], 'course.seats' => ['nullable', 'integer', 'min:1']] : [],
            'answers' => ['nullable', 'array', 'max:20'],
            'answers.*' => ['nullable', 'string', 'max:200'],
            'consent' => ['accepted'],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function attributes(): array
    {
        return ['score' => __('score'), 'course.on' => __('date of the course')];
    }
}
