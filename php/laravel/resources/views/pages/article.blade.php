<x-page :title="$article->title">
    @if ($article->category)
        <p>In {{ $article->category->name }}</p>
    @endif
    <p>{{ $article->body }}</p>
</x-page>
