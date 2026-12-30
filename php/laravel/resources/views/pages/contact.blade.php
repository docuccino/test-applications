<x-page title="Contact">
    <p>Write to help@example.com, or leave a message.</p>
    @if (session('status'))
        <p role="status">{{ session('status') }}</p>
    @endif
    <form method="POST" action="{{ route('contact.store') }}">
        @csrf
        <label>Email <input name="email" type="email" value="{{ old('email') }}" required></label>
        @error('email')
            <p role="alert">{{ $message }}</p>
        @enderror
        <label>Message <textarea name="message" maxlength="2000" required>{{ old('message') }}</textarea></label>
        @error('message')
            <p role="alert">{{ $message }}</p>
        @enderror
        <button>Send</button>
    </form>
</x-page>
