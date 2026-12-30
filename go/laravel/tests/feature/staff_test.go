package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestARoleDoesNotTakeAdministrationAway(t *testing.T) {
	client := tests.New(t)
	boss, other := client.Create(factories.User, with(models.RoleAgent, true)), client.Create(factories.User, with(models.RoleAgent, true))
	in := client.ActingAs(&boss)

	expect(t, in.PutJSON("/api/admin/users/2/role", object{"role": "supervisor"}), 200, "a role alone")
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "role": "supervisor", "is_admin": true})
	expect(t, in.PutJSON("/api/admin/users/2/role", object{"role": "supervisor", "admin": false}), 200, "no administrator any more")
	client.AssertDatabaseHas("users", db.Values{"id": other.ID, "is_admin": false})

	expect(t, in.PutJSON("/api/admin/users/1/role", object{"role": "billing"}), 200, "another role for oneself")
	expect(t, in.PutJSON("/api/admin/users/1/role", object{"role": "billing", "admin": false}), 422, "one's own right")
	client.AssertDatabaseHas("users", db.Values{"id": boss.ID, "role": "billing", "is_admin": true})
}

// Of two administrators who turn on each other at once, one is left.
func TestOneAdministratorIsAlwaysLeft(t *testing.T) {
	for name, first := range map[string]db.Values{
		"no administrator any more": {"is_admin": false},
		"suspended":                 {"suspended_at": time.Now()},
	} {
		client := tests.New(t)
		left, second := client.Create(factories.User, with(models.RoleAgent, true)), client.Create(factories.User, with(models.RoleAgent, true))
		body := &late{first: func() {
			gone := second
			if err := model.Update(client.Context(), &gone, first); err != nil {
				t.Fatal(err)
			}
		}, Reader: strings.NewReader(`{"role":"agent","admin":false}`)}
		request, err := http.NewRequest("PUT", "/api/admin/users/1/role", body)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json")
		expect(t, tokenOf(t, client, second, "admin").Do(request), 409, name)
		client.AssertDatabaseHas("users", db.Values{"id": left.ID, "is_admin": true})
		// This is the account as it was when the request began.
		expect(t, client.ActingAs(&second).PostJSON("/api/admin/users/1/suspension", nil), 409, name+", suspending")
		client.AssertDatabaseHas("users", db.Values{"id": left.ID, "suspended_at": nil})
	}
}

func TestACustomerIsInNoTeam(t *testing.T) {
	client := tests.New(t)
	boss, customer := client.Create(factories.User, with(models.RoleAgent, true)), client.Create(factories.User, with(models.RoleCustomer, false))
	team := client.Create(factories.Team)
	expect(t, client.ActingAs(&boss).PostJSON("/api/teams/"+team.Slug+"/members", object{"user_id": customer.ID, "role": "agent"}), 422, "a customer in a team")
}

func TestTheWorkloadIsWhatIsNotDone(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, with(models.RoleAgent, true))
	client.Create(factories.User, with(models.RoleCustomer, false))
	for _, status := range []models.TicketStatus{models.TicketOpen, models.TicketPending, models.TicketResolved, models.TicketClosed} {
		client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID, ticket.Status = &boss.ID, status })
	}
	var workload []struct{ Open int }
	decode(t, client.ActingAs(&boss).GetJSON("/api/admin/reports/workload"), &workload)
	if len(workload) != 1 || workload[0].Open != 2 {
		t.Errorf("the workload is %v", workload)
	}
}

func TestEveryTeamHasANameAndAnAddressOfItsOwn(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, with(models.RoleAgent, true))
	in := client.ActingAs(&boss)
	expect(t, in.PostJSON("/api/teams", object{"name": "First line"}), 201, "a team")
	expect(t, in.PostJSON("/api/teams", object{"name": "Second line"}), 201, "another team")
	expect(t, in.PostJSON("/api/teams", object{"name": "First-line!"}), 422, "another name with the same address")
	expect(t, in.PostJSON("/api/teams", object{"name": "?!"}), 422, "a name without an address")
	expect(t, in.PatchJSON("/api/teams/second-line", object{"name": "first line"}), 422, "the name of another team")
	expect(t, in.PatchJSON("/api/teams/second-line", object{"name": "?!"}), 422, "a new name without an address")
	expect(t, in.PatchJSON("/api/teams/second-line", object{"name": "Second Line"}), 200, "its own name again")
	expect(t, in.PatchJSON("/api/teams/second-line", object{"name": "Third line"}), 200, "a new name")
	expect(t, in.PostJSON("/api/teams", object{"name": "Third Line"}), 422, "a name that another team took later")
	expect(t, in.PostJSON("/api/teams", object{"name": "Second line"}), 422, "the address that a team kept")
}

func TestAnArticleNeedsAnAddress(t *testing.T) {
	client := tests.New(t)
	author, category := client.Create(factories.User), client.Create(factories.Category)
	expect(t, client.ActingAs(&author).PostJSON("/api/articles", object{
		"title": "?!?!?!", "category_id": category.ID, "body": "Open the order and choose Cancel.",
	}), 422, "a title without a letter")
}

// No answer shows the notes, so whoever replaces a customer cannot send them back.
func TestNotesThatWereNotSentStay(t *testing.T) {
	client := tests.New(t)
	agent := client.Create(factories.User)
	customer := client.Create(factories.Customer, func(c *models.Customer) { c.InternalNotes = new("Call after ten.") })
	in, target := client.ActingAs(&agent), "/api/customers/"+customer.ID.String()
	whole := object{"name": "Kim Vale", "email": customer.Email, "plan": "free", "address": object{
		"line1": "2 High Street", "city": "Riverton", "postal_code": "9876 ZX", "country": "NL",
	}}
	expect(t, in.PutJSON(target, whole), 200, "without notes")
	client.AssertDatabaseHas("customers", db.Values{"id": customer.ID, "internal_notes": "Call after ten."})
	whole["notes"] = nil
	expect(t, in.PutJSON(target, whole), 200, "with empty notes")
	client.AssertDatabaseHas("customers", db.Values{"id": customer.ID, "internal_notes": nil})
}

func TestACategoryWithOthersBelowItStays(t *testing.T) {
	client := tests.New(t)
	boss, above := client.Create(factories.User, with(models.RoleAgent, true)), client.Create(factories.Category)
	client.Create(factories.Category, func(c *models.Category) { c.ParentID = &above.ID })
	expect(t, client.ActingAs(&boss).DeleteJSON("/api/categories/1", nil), 409, "a category with one below it")
}

// Whoever finished a lot has no more to do than others.
func TestTheWorkloadBeginsWithWhoHasMostToDo(t *testing.T) {
	client := tests.New(t)
	boss, busy := client.Create(factories.User, with(models.RoleAgent, true)), client.Create(factories.User)
	for _, status := range []models.TicketStatus{models.TicketClosed, models.TicketClosed, models.TicketClosed, models.TicketOpen} {
		client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID, ticket.Status = &boss.ID, status })
	}
	for range 2 {
		client.Create(factories.Ticket, func(ticket *models.Ticket) { ticket.AssigneeID, ticket.Status = &busy.ID, models.TicketOpen })
	}
	var workload []struct{ Open int }
	decode(t, client.ActingAs(&boss).GetJSON("/api/admin/reports/workload"), &workload)
	if len(workload) != 2 || workload[0].Open != 2 || workload[1].Open != 1 {
		t.Errorf("the workload is %v", workload)
	}
}

func TestADeviceThatIsBackCanBeDeleted(t *testing.T) {
	today := date.Of(time.Now().UTC())
	for name, test := range map[string]struct {
		from, until int
		status      int
		current     bool
	}{
		"a loan that is over":           {-30, -1, 204, false},
		"a loan that ends today":        {-30, 0, 409, true},
		"a loan that begins next month": {30, 60, 409, false},
	} {
		client := tests.New(t)
		technician, device := client.Create(factories.User, with(models.RoleTechnician, false)), client.Create(factories.Device)
		client.Create(factories.Loan, func(loan *models.Loan) {
			loan.DeviceID, loan.StartsOn, loan.DueOn = device.ID, today.AddDays(test.from), today.AddDays(test.until)
		})
		in, target := client.ActingAs(&technician), "/api/v2/devices/"+device.ID.String()
		var shown struct {
			CurrentLoan *struct{} `json:"current_loan"`
		}
		decode(t, in.GetJSON(target), &shown)
		if (shown.CurrentLoan != nil) != test.current {
			t.Errorf("%s: the current loan is %v", name, shown.CurrentLoan)
		}
		expect(t, in.DeleteJSON(target, nil), test.status, name)
	}
}

func TestACancelledBookingTakesNoPlaces(t *testing.T) {
	client := tests.New(t)
	course := client.Create(factories.Course)
	slot := client.Create(factories.Slot, func(s *models.Slot) {
		s.CourseID, s.Capacity, s.StartsAt = course.ID, 2, time.Now().Add(48*time.Hour)
	})
	client.Create(factories.Booking, func(b *models.Booking) { b.SlotID, b.Seats, b.Status = slot.ID, 2, models.BookingCancelled })
	expect(t, client.PostJSON("/api/v2/bookings", object{"slot_id": slot.ID, "name": "Robin", "email": "r@example.com", "email_again": "r@example.com", "seats": 2}), 201, "the places of a cancelled booking")
}

func TestADeviceOnLoanDoesNotSayToWhom(t *testing.T) {
	client := tests.New(t)
	technician, device := client.Create(factories.User, with(models.RoleTechnician, false)), client.Create(factories.Device)
	client.Create(factories.Loan, func(loan *models.Loan) { loan.DeviceID, loan.Borrower = device.ID, "Garden Centre" })
	res := tokenOf(t, client, technician, "devices:write").DeleteJSON("/api/v2/devices/"+device.ID.String(), nil)
	expect(t, res, 409, "deleting a device on loan")
	if strings.Contains(string(res.Body), "Garden") {
		t.Errorf("a token that may not read loans hears of one: %s", res.Body)
	}
}
