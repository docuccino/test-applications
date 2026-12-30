<x-page title="Sign in">
    <form method="POST" action="{{ route('login.store') }}">
        @csrf
        <label>Email <input name="email" type="email" value="{{ old('email') }}" autocomplete="username" required></label>
        @error('email')
            <p role="alert">{{ $message }}</p>
        @enderror
        <label>Password <input name="password" type="password" autocomplete="current-password" required></label>
        @error('password')
            <p role="alert">{{ $message }}</p>
        @enderror
        <button>Sign in</button>
    </form>
</x-page>
