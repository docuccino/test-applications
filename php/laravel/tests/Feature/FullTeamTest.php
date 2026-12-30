<?php

declare(strict_types=1);

use App\Data\TeamSettings;
use App\Enums\Role;
use App\Enums\TicketStatus;
use App\Models\Team;
use App\Models\Ticket;

use function Pest\Laravel\deleteJson;
use function Pest\Laravel\patchJson;
use function Pest\Laravel\postJson;

const FULL = "The team can't take any more tickets.";

function teamFor(int $most): Team
{
    return Team::factory()->create(['settings' => new TeamSettings(max_open: $most)]);
}

it('moves no more open tickets to a team than it can take', function () {
    $team = teamFor(1);
    [$first, $second] = Ticket::factory()->count(2)->create(['status' => TicketStatus::Open]);
    $token = tokenOf(somebody(Role::Supervisor), 'tickets:write');

    patchJson("/api/tickets/{$first->id}", ['team_id' => $team->id], $token)->assertOk();
    patchJson("/api/tickets/{$second->id}", ['team_id' => $team->id], $token)->assertTooManyRequests()->assertJsonPath('message', FULL);
    expect($team->tickets()->count())->toBe(1);

    // What is in the team already can still change, and one that waits for the customer takes no place.
    patchJson("/api/tickets/{$first->id}", ['team_id' => $team->id, 'subject' => 'Another subject'], $token)->assertOk();
    $waiting = Ticket::factory()->create(['status' => TicketStatus::Pending]);
    patchJson("/api/tickets/{$waiting->id}", ['team_id' => $team->id], $token)->assertOk();
    patchJson("/api/tickets/{$first->id}", ['team_id' => null], $token)->assertOk();
    patchJson("/api/tickets/{$second->id}", ['team_id' => $team->id], $token)->assertOk();
});

it('opens no ticket again when the team is full', function (TicketStatus $was) {
    $team = teamFor(1);
    $ticket = Ticket::factory()->for($team)->create(['status' => $was]);
    $other = Ticket::factory()->for($team)->create(['status' => TicketStatus::Open]);
    $token = tokenOf(somebody(Role::Supervisor), 'tickets:write');

    postJson("/api/tickets/{$ticket->id}/transitions", ['status' => 'open'], $token)->assertTooManyRequests()->assertJsonPath('message', FULL);
    expect($ticket->refresh()->status)->toBe($was);
    postJson("/api/tickets/{$other->id}/transitions", ['status' => 'resolved'], $token)->assertCreated();
    postJson("/api/tickets/{$ticket->id}/transitions", ['status' => 'open'], $token)->assertOk();
})->with([TicketStatus::Pending, TicketStatus::Resolved]);

it('restores no open ticket when the team is full', function () {
    $team = teamFor(1);
    $ticket = Ticket::factory()->for($team)->create(['status' => TicketStatus::Open]);
    $token = tokenOf(somebody(Role::Supervisor), 'tickets:write');
    deleteJson("/api/tickets/{$ticket->id}", [], $token)->assertNoContent();
    $other = Ticket::factory()->for($team)->create(['status' => TicketStatus::Open]);

    postJson("/api/tickets/{$ticket->id}/restore", [], $token)->assertTooManyRequests()->assertJsonPath('message', FULL);
    $other->moveTo(TicketStatus::Resolved);
    postJson("/api/tickets/{$ticket->id}/restore", [], $token)->assertOk()->assertJsonPath('deleted_at', null);
});
