<?php

declare(strict_types=1);

use App\Enums\Role;
use App\Models\Attachment;
use App\Models\Comment;
use App\Models\Slot;
use App\Models\Ticket;
use App\Models\User;
use Illuminate\Auth\Notifications\ResetPassword;
use Illuminate\Auth\Notifications\VerifyEmail;
use Illuminate\Foundation\Testing\RefreshDatabase;
use Illuminate\Http\UploadedFile;
use Illuminate\Notifications\Messages\MailMessage;
use Illuminate\Support\Facades\Storage;
use Tests\TestCase;

pest()->extend(TestCase::class)->in('Evidence', 'Feature');
pest()->use(RefreshDatabase::class)->in('Feature');

/**
 * A real token that has only these scopes, in place of whoever sent the last request.
 *
 * @return array<string, string> the header to send
 */
function tokenOf(User $user, string ...$scopes): array
{
    app('auth')->forgetGuards();

    return ['Authorization' => 'Bearer '.$user->createToken('test', array_values($scopes))->plainTextToken];
}

function somebody(Role $role = Role::Agent, bool $admin = false): User
{
    return User::factory()->create(['role' => $role, 'is_admin' => $admin])->refresh();
}

/**
 * Where the button in a mail leads.
 */
function linkIn(ResetPassword|VerifyEmail $notification, User $user): string
{
    $mail = $notification->toMail($user);
    assert($mail instanceof MailMessage && is_string($mail->actionUrl));

    return $mail->actionUrl;
}

/**
 * A file that hangs on something, and is really there.
 */
function fileOn(Ticket|Comment $owner): Attachment
{
    Storage::disk('local')->put('attachments/secret.txt', 'secret');

    return $owner->attachments()->create(['name' => 'secret.txt', 'path' => 'attachments/secret.txt', 'content_type' => 'text/plain', 'size' => 6]);
}

/**
 * A file as PHP receives it. The fakes of Laravel answer for the kind by their name, so they hide what is in them.
 */
function upload(string $name, string $content): UploadedFile
{
    $path = (string) tempnam(sys_get_temp_dir(), 'upload');
    file_put_contents($path, $content);

    return new UploadedFile($path, $name, test: true);
}

/**
 * @param  array<string, mixed>  $fields
 * @return array<string, mixed>
 */
function aBooking(Slot $slot, array $fields = []): array
{
    return ['slot_id' => $slot->id, 'name' => 'Kim Vale', 'email' => 'kim@example.com', 'email_again' => 'kim@example.com', 'seats' => 1, ...$fields];
}
