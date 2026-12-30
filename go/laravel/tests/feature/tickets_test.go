package feature_test

import (
	"fmt"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestATicketGoesOnlyToStaff(t *testing.T) {
	client := tests.New(t)
	boss, customer := client.Create(factories.User, with(models.RoleSupervisor, true)), client.Create(factories.User, with(models.RoleCustomer, false))
	ticket := client.Create(factories.Ticket)
	expect(t, client.ActingAs(&boss).PutJSON("/api/tickets/1/assignee", object{"user_id": customer.ID}), 422, "a customer as the agent")
	client.AssertDatabaseHas("tickets", db.Values{"id": ticket.ID, "assignee_id": nil})
}

func TestThePlanOfACustomerNeedsItsScope(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User)
	target := "/api/tickets?filter[plan]=premium"
	expect(t, tokenOf(t, client, agent, "tickets:read").GetJSON(target), 400, "a token for tickets only")
	expect(t, tokenOf(t, client, agent, "tickets:read", "customers:read").GetJSON(target), 200, "a token for customers too")
}

func TestATagIsGivenOnce(t *testing.T) {
	client := tests.New(t)
	agent, customer, tag := client.Create(factories.User), client.Create(factories.Customer), client.Create(factories.Tag)
	expect(t, client.ActingAs(&agent).PostJSON("/api/tickets", object{
		"customer_id": customer.ID, "subject": "It broke", "body": "Again.", "priority": 2, "channel": "web", "tag_ids": []int64{tag.ID, tag.ID},
	}), 422, "one tag twice")
}

func TestAnImportTakesAllTicketsOrNone(t *testing.T) {
	client := tests.New(t)
	agent, customer := client.Create(factories.User), client.Create(factories.Customer)
	// The database refuses the second ticket.
	if _, err := db.From(client.Context()).Exec(client.Context(), `create trigger refuse before insert on tickets when new.subject = 'Second' begin select raise(abort, 'no'); end`); err != nil {
		t.Fatal(err)
	}
	expect(t, client.ActingAs(&agent).PostJSON("/api/tickets/import", []object{
		{"customer_email": customer.Email, "subject": "First", "body": "x"}, {"customer_email": customer.Email, "subject": "Second", "body": "x"},
	}), 500, "an import that fails half way")
	client.AssertDatabaseEmpty("tickets")
}

func TestWhatWasAskedForIsKept(t *testing.T) {
	client := tests.New(t)
	agent, customer := client.Create(factories.User), client.Create(factories.Customer)
	in := client.ActingAs(&agent)
	expect(t, in.PostJSON("/api/tickets", object{
		"customer_id": customer.ID, "subject": "Call me back", "body": "Please.", "priority": 4, "channel": "phone",
		"contact": object{"name": "Kim", "phone": "+44 20 7946 0123"},
	}), 201, "a ticket by phone")
	ticket := client.Find[models.Ticket](1)
	if err := model.Update(client.Context(), &ticket, db.Values{"assignee_id": agent.ID}); err != nil {
		t.Fatal(err)
	}
	expect(t, in.PostJSON("/api/tickets/1/transitions", object{"status": "closed", "reason": "It was a duplicate."}), 202, "closing it")

	var got struct {
		Contact models.Contact `json:"contact"`
		Reason  string         `json:"status_reason"`
	}
	decode(t, in.GetJSON("/api/tickets/1"), &got)
	if got.Contact.Phone != "+44 20 7946 0123" || got.Reason != "It was a duplicate." {
		t.Errorf("the ticket has %+v", got)
	}
}

func TestATeamHasNoMoreOpenTicketsThanItTakes(t *testing.T) {
	client := parallel(t)
	boss := client.Create(factories.User, with(models.RoleSupervisor, true))
	in := client.ActingAs(&boss)
	team := client.Create(factories.Team, func(team *models.Team) { team.Settings = db.NewJSON(models.TeamSettings{MaxOpen: 1}) })
	tickets := client.CreateMany(2, factories.Ticket)
	var all sync.WaitGroup
	for _, ticket := range tickets {
		all.Go(func() {
			in.PatchJSON(fmt.Sprintf("/api/tickets/%d", ticket.ID), object{"team_id": team.ID})
		})
	}
	all.Wait()
	if n, err := model.Query[models.Ticket]().WhereEq("team_id", team.ID).Count(client.Context()); err != nil || n != 1 {
		t.Errorf("%d tickets went to a team that takes one (%v)", n, err)
	}

	waiting := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.TeamID, ticket.Status = &team.ID, models.TicketPending })
	deleted := client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.TeamID, ticket.DeletedAt = &team.ID, new(client.Now()) })
	first, err := model.Query[models.Ticket]().WhereEq("team_id", team.ID).WhereEq("status", models.TicketOpen).WhereNull("deleted_at").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	reopen, restore := fmt.Sprintf("/api/tickets/%d/transitions", waiting.ID), fmt.Sprintf("/api/tickets/%d/restore", deleted.ID)
	expect(t, in.PatchJSON(fmt.Sprintf("/api/tickets/%d", first.ID), object{"team_id": team.ID, "subject": "It broke again"}), 200, "one that has its place")
	expect(t, in.PostJSON(reopen, object{"status": "open"}), 429, "open again, in a full team")
	expect(t, in.PostJSON(restore, nil), 429, "restored, in a full team")
	expect(t, in.PostJSON(fmt.Sprintf("/api/tickets/%d/transitions", first.ID), object{"status": "resolved"}), 201, "the open one is done")
	expect(t, in.PostJSON(reopen, object{"status": "open"}), 200, "open again, in its place")
}
