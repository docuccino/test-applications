<?php

declare(strict_types=1);

namespace App\Http\Controllers;

use App\Auth\SignIn;
use App\Data\UserData;
use App\Http\Requests\SignInRequest;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\RedirectResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Validation\ValidationException;

/**
 * Signing in with a cookie, for the pages and for an application in the browser.
 */
final readonly class SessionController
{
    public function __construct(private SignIn $signIn) {}

    public function store(SignInRequest $request): JsonResponse
    {
        $user = $this->attempt($request);

        return $user === null
            ? response()->json(['two_factor' => true])->header('Cache-Control', 'no-store')
            : response()->json($user);
    }

    /**
     * The form of the page. It goes on to the page that asked to sign in.
     */
    public function storeInBrowser(SignInRequest $request): RedirectResponse
    {
        try {
            $user = $this->attempt($request);
        } catch (ValidationException $e) {
            // Without this it goes to the page that the request says it came from.
            throw $e->redirectTo(route('login'));
        }

        return $user === null ? to_route('two-factor.challenge') : redirect()->intended(route('home'));
    }

    public function destroy(Request $request): Response
    {
        $this->signIn->leave($request);

        return response()->noContent();
    }

    private function attempt(SignInRequest $request): ?UserData
    {
        $user = $this->signIn->withPassword(
            $request,
            $request->string('email')->value(),
            $request->string('password')->value(),
            $request->boolean('remember'),
        );

        return $user === null ? null : UserData::from($user);
    }
}
