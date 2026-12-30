package feature_test

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// unscoped are the lookups that see what was deleted or not announced.
var unscoped = regexp.MustCompile(`model\.(Query|FromRoute|FromRouteBy|Find)\[models\.(Ticket|Customer|Comment|Slot)\]`)

// maySeeAll are the files that need such a lookup, and how often.
var maySeeAll = map[string]int{
	// The list has a filter for deleted tickets, and restoring one has to find it.
	"handlers/tickets/tickets.go": 2,
	// A new ticket needs a number that no other had, and a mail makes one ticket
	// only, also when that was deleted.
	"ticketing/ticketing.go": 2,
}

func TestLookupsBeginWithoutWhatIsHidden(t *testing.T) {
	seen := 0
	err := filepath.WalkDir("../..", func(path string, file fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := filepath.ToSlash(strings.TrimPrefix(path, "../../"))
		if file.IsDir() && slices.Contains([]string{"models", "tests", "database", "storage"}, name) {
			return filepath.SkipDir
		}
		if filepath.Ext(name) != ".go" {
			return nil
		}
		content, err := os.ReadFile(path)
		found := len(unscoped.FindAll(content, -1))
		seen += found
		if found != maySeeAll[name] {
			t.Errorf("%s has %d lookups that also find what is hidden, want %d. Begin them with models.Tickets, Customers, Comments or Slots.", name, found, maySeeAll[name])
		}

		return err
	})
	if err != nil || seen == 0 {
		t.Errorf("the test found %d lookups, so it no longer sees them: %v", seen, err)
	}
}

func send(client *laraveltest.Client, method, target string) *webtest.Response {
	request := httptest.NewRequest(method, target, strings.NewReader("{}"))
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")

	return client.WithoutRedirects().Do(request)
}

func TestADeletedTicketIsNowhere(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, with(models.RoleSupervisor, true))
	in := client.ActingAs(&user)
	gone := client.Create(factories.Ticket, func(ticket *models.Ticket) {
		ticket.Status, ticket.AssigneeID, ticket.DeletedAt = models.TicketResolved, &user.ID, new(time.Now())
	})
	comment := models.Comment{UserID: user.ID, Body: "Old"}
	file := models.Attachment{Name: "a.txt", Path: "a.txt", ContentType: "text/plain"}
	below := models.Attachment{Name: "b.txt", Path: "b.txt", ContentType: "text/plain"}
	ctx := client.Context()
	if err := errors.Join(
		model.CreateRelated(ctx, &gone, &comment),
		model.CreateRelated(ctx, &gone, &file),
		model.CreateRelated(ctx, &comment, &below),
		model.CreateRelated(ctx, &gone, &models.Rating{Score: 5}),
	); err != nil {
		t.Fatal(err)
	}

	target := "/api/tickets/1"
	for _, request := range [][2]string{
		{"GET", target}, {"PATCH", target}, {"DELETE", target}, {"GET", "/api/references/HD-000001"},
		{"GET", target + "/comments"}, {"POST", target + "/comments"}, {"GET", target + "/comments/1"},
		{"PATCH", "/api/comments/1"}, {"DELETE", "/api/comments/1"},
		{"PUT", target + "/assignee"}, {"DELETE", target + "/assignee"}, {"PUT", target + "/tags"},
		{"POST", target + "/transitions"}, {"POST", target + "/attachments"},
		{"GET", "/api/attachments/" + file.ID.String()}, {"DELETE", "/api/attachments/" + file.ID.String()},
		{"GET", "/api/attachments/" + below.ID.String()}, {"DELETE", "/api/attachments/" + below.ID.String()},
		{"GET", target + "/rating"}, {"POST", target + "/rating"},
	} {
		if res := send(in, request[0], request[1]); res.Status != http.StatusNotFound {
			t.Errorf("%s %s: got %d, want 404: %.200s", request[0], request[1], res.Status, res.Body)
		}
	}

	for _, page := range []string{"/api/customers", "/api/customers/" + gone.CustomerID.String(), "/api/teams", "/api/admin/reports/volume?from=2020-01-01", "/api/tickets/export"} {
		if res := in.GetJSON(page); res.Status != http.StatusOK || strings.Contains(res.Body, gone.Subject) || strings.Contains(res.Body, `"tickets_count":1`) || strings.Contains(res.Body, `"tickets":1`) {
			t.Errorf("%s still counts or shows the ticket: %d %.400s", page, res.Status, res.Body)
		}
	}
	if res := in.GetJSON("/api/admin/reports/workload"); !strings.Contains(res.Body, `"open":0`) || strings.Contains(res.Body, `"open":1`) {
		t.Errorf("the workload counts it: %s", res.Body)
	}
	if res := in.GetJSON("/api/admin/reports/satisfaction"); res.Status != http.StatusNoContent {
		t.Errorf("its rating counts: %d %s", res.Status, res.Body)
	}
}

func TestADeletedCustomerIsNowhere(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, with(models.RoleBilling, true))
	in := client.ActingAs(&user)
	gone := client.Create(factories.Customer, func(customer *models.Customer) { customer.DeletedAt = new(time.Now()) })

	target := "/api/customers/" + gone.ID.String()
	for _, request := range [][2]string{{"GET", target}, {"PUT", target}, {"DELETE", target}, {"GET", target + "/statement"}} {
		if res := send(in, request[0], request[1]); res.Status != http.StatusNotFound {
			t.Errorf("%s %s: got %d, want 404: %.200s", request[0], request[1], res.Status, res.Body)
		}
	}
	if res := in.PostJSON("/api/invoices", object{"customer_id": gone.ID}); !strings.Contains(res.Body, `"customer_id"`) {
		t.Errorf("it can be billed: %s", res.Body)
	}
	if res := in.PostJSON("/api/tickets/import", []object{{"customer_email": gone.Email, "subject": "Old"}}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("tickets can be imported for it: %d %s", res.Status, res.Body)
	}
}

func TestACourseThatIsNotAnnouncedIsNowhere(t *testing.T) {
	client := tests.New(t)
	course := client.Create(factories.Course, func(course *models.Course) { course.Stage = models.StageDraft })
	slot := client.Create(factories.Slot, func(slot *models.Slot) { slot.CourseID = course.ID })
	user := client.Create(factories.User)

	for _, res := range []struct {
		name   string
		status int
	}{
		{"booking", client.PostJSON("/api/v2/bookings", object{"slot_id": slot.ID, "name": "Alex", "email": "a@example.com", "email_again": "a@example.com", "seats": 1}).Status},
		{"holding", client.ActingAs(&user).PostJSON("/api/v2/slots/1/hold", object{"minutes": 5}).Status},
		{"reading", client.GetJSON("/api/v2/courses/" + course.Slug).Status},
	} {
		if res.status != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", res.name, res.status)
		}
	}
	if res := client.WithHeader("Accept", "text/event-stream").Get("/api/v2/live/slots"); strings.Contains(res.Body, "occupancy") {
		t.Errorf("its slot is live: %s", res.Body)
	}
}

func TestDraftsAreNotCounted(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Article, func(article *models.Article) { article.Status = models.ArticleDraft })
	if res := client.GetJSON("/api/categories"); !strings.Contains(res.Body, `"articles_count":0`) {
		t.Errorf("got %s", res.Body)
	}
}
