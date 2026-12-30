<?php

declare(strict_types=1);

namespace App\Http\Requests;

use App\Models\Article;
use App\Models\Category;
use App\Models\Tag;
use Illuminate\Auth\Access\Response;
use Illuminate\Foundation\Http\FormRequest;
use Illuminate\Support\Facades\Gate;
use Illuminate\Support\Str;
use Illuminate\Validation\Rule;

/**
 * What an author fills in, for a new article and for a change. A change sends the whole form again.
 */
final class SaveArticleRequest extends FormRequest
{
    public function authorize(): Response
    {
        $article = $this->route('article');

        return $article instanceof Article ? Gate::inspect('update', $article) : Response::allow();
    }

    /**
     * An article without a slug gets one from its title.
     */
    protected function prepareForValidation(): void
    {
        $title = $this->input('title');
        if ($this->input('slug') === null && is_string($title)) {
            $this->merge(['slug' => Str::slug($title)]);
        }
    }

    /**
     * @return array<string, list<mixed>>
     */
    public function rules(): array
    {
        return [
            'title' => ['required', 'string', 'between:5,120'],
            // A title without a letter gives no slug, so then the author has to.
            'slug' => [is_string($this->input('title')) ? 'required' : 'nullable', 'string', 'max:120', 'regex:/^[a-z0-9]+(-[a-z0-9]+)*\z/', Rule::unique(Article::class)->ignore($this->route('article'))],
            'category_id' => ['required', 'integer', Rule::exists(Category::class, 'id')],
            'excerpt' => ['nullable', 'string', 'max:300'],
            'body' => ['required', 'string', 'min:20', 'max:50000'],
            'tag_ids' => ['nullable', 'list', 'max:8'],
            'tag_ids.*' => ['integer', 'distinct', Rule::exists(Tag::class, 'id')],
        ];
    }

    /**
     * @return array<string, string>
     */
    public function messages(): array
    {
        return ['slug.unique' => 'Another article already has this slug.'];
    }

    /**
     * What goes in the table. A field that was left out is empty again.
     *
     * @return array<string, mixed>
     */
    public function fields(): array
    {
        $fields = $this->validated();
        unset($fields['tag_ids']);

        return ['excerpt' => null, ...$fields];
    }
}
