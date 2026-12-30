package evidence_test

import (
	"strings"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

// tooMany sends each route with a limit one request more than it takes.
func tooMany(t *testing.T, r *recorder) {
	for _, route := range []struct {
		method, path, target string
		limit                int
		as                   func(*laraveltest.Client) *laraveltest.Client
	}{
		{"POST", "/api/tokens", "", 10, nil},
		{"POST", "/api/articles/{article}/votes", "/api/articles/cancel/votes", 20, nil},
		{"GET", "/api/v2/carrier", "/api/v2/carrier?region=nowhere", 30, nil},
		{"POST", "/api/v2/feedback", "", 10, nil},
		{"POST", "/api/v2/registrations", "", 10, nil},
		{"POST", "/api/framework/registrations", "", 30, nil},
		{"POST", "/api/framework/questions", "", 20, asSomebody},
		{"POST", "/api/framework/questions/stream", "", 20, asSomebody},
		{"POST", "/api/framework/questions/vercel", "", 20, asSomebody},
		{"POST", "/api/framework/questions/agui", "", 20, asSomebody},
		{"POST", "/api/framework/questions/suggestions", "", 20, asSomebody},
		{"POST", "/api/framework/repairs", "", 20, asSomebody},
		{"POST", "/api/framework/repairs/decisions", "", 20, asSomebody},
		{"PUT", "/api/profile", "", 10, asSomebody},
		{"PATCH", "/api/profile", "", 10, asSomebody},
		{"PUT", "/api/profile/password", "", 10, asSomebody},
		{"POST", "/auth/confirm-password", "", 10, asSomebody},
		{"POST", "/api/webhooks/{webhook}/deliveries", "/api/webhooks/9/deliveries", 10, asSomebody},
		{"GET", "/passwords/reset/{token}", "/passwords/reset/nothing", 10, nil},
		{"POST", "/passwords/reset", "", 10, nil},
		{"GET", "/auth/email/verify/{id}/{hash}", "/auth/email/verify/1/nothing", 6, asSomebody},
		{"GET", "/auth/{provider}/redirect", "/auth/google/redirect", 10, fromGoogle},
		{"GET", "/auth/{provider}/callback", "/auth/google/callback", 10, fromGoogle},
	} {
		client := helpdesk(t)
		if route.as != nil {
			client = route.as(client)
		}
		if route.target == "" {
			route.target = route.path
		}
		var body any
		if route.method != "GET" {
			body = object{}
		}
		r.on(route.method, route.path).flood(route.limit, client, route.target, body)
	}
}

func asSomebody(client *laraveltest.Client) *laraveltest.Client {
	user := client.Create(factories.User, asTechnician)

	return client.ActingAs(&user)
}

func fromGoogle(client *laraveltest.Client) *laraveltest.Client {
	return client.FakeSocial(social.Google, &social.Profile{Provider: social.Google, ID: "g-1", Email: "new@example.com"})
}

// refusals are the answers that a route shares with another method of its
// address, or with its neighbours. They are easy to forget, so they stand together.
func refusals(t *testing.T, r *recorder) {
	client := helpdesk(t)
	boss := client.Create(factories.User, asAdmin, asTechnician)
	in := client.ActingAs(&boss)
	customer := client.Create(factories.Customer)
	client.Create(factories.Article, func(article *models.Article) { article.Slug = "draft" })
	client.Create(factories.Category)
	client.Create(factories.Team, func(team *models.Team) { team.Slug = "first-line" })
	client.Create(factories.Credit, sam)
	_, devices := stock(t, client)

	in.PostJSON("/api/webhooks", object{"url": "https://hooks.example.com/a", "secret": "0123456789abcdef", "events": []string{"ticket.created"}}).AssertCreated()

	const missing = "00000000-0000-0000-0000-000000000001"
	machine := client.WithHeader("X-Integration-Key", "integration-key")
	screen := client.WithHeader("X-Screen-Key", "desk-7")
	for _, request := range []struct {
		method, path, name string
		as                 *laraveltest.Client
		status             int
		target             string
		body               any
	}{
		{"PATCH", "/api/articles/{article}", "missing", in, 404, "/api/articles/nothing", object{"title": "Any"}},
		{"PATCH", "/api/articles/{article}", "bad", in, 422, "/api/articles/draft", object{"title": ""}},
		{"POST", "/api/articles/{article}/publication", "missing", in, 404, "/api/articles/nothing/publication", nil},
		{"PATCH", "/api/categories/{category}", "missing", in, 404, "/api/categories/99", object{"name": "Any"}},
		{"PATCH", "/api/categories/{category}", "bad", in, 422, "/api/categories/1", object{"name": ""}},
		{"PUT", "/api/profile", "bad", in, 422, "/api/profile", object{"name": "", "email": "x"}},
		{"PUT", "/api/tickets/{ticket}/tags", "missing", in, 404, "/api/tickets/99/tags", object{"tags": []int{}}},
		{"PATCH", "/api/customers/{customer}", "missing", in, 404, "/api/customers/" + missing, object{"name": "Any"}},
		{"PATCH", "/api/customers/{customer}", "bad", in, 422, "/api/customers/" + customer.ID.String(), object{"name": "", "email": "x"}},
		{"GET", "/api/customers/{customer}/statement", "missing", in, 404, "/api/customers/" + missing + "/statement?month=2026-11", nil},
		{"PATCH", "/api/teams/{team:slug}/service-level", "missing team", in, 404, "/api/teams/nothing/service-level", object{"first_response_minutes": 60, "business_hours": true}},
		{"PATCH", "/api/teams/{team:slug}/service-level", "bad", in, 422, "/api/teams/first-line/service-level", object{"first_response_minutes": 0}},
		{"PATCH", "/api/webhooks/{webhook}", "missing", in, 404, "/api/webhooks/99", object{"url": "https://hooks.example.com/a", "secret": "0123456789abcdef", "events": []string{"ticket.created"}}},
		{"PATCH", "/api/webhooks/{webhook}", "bad", in, 422, "/api/webhooks/1", object{}},
		{"POST", "/api/terminals/{credit}/charges", "missing credit", machine, 404, "/api/terminals/9/charges", object{"amount": 1, "reference": "COUNTER-9"}},
		{"POST", "/api/terminals/{credit}/charges", "nothing right", machine, 422, "/api/terminals/1/charges", object{"amount": 0, "reference": "x"}},
		{"PUT", "/api/v2/devices/{device}", "missing", in, 404, "/api/v2/devices/" + missing, object{}},
		{"PUT", "/api/v2/devices/{device}", "bad", in, 422, "/api/v2/devices/" + devices[0].ID.String(), object{"name": ""}},
		{"PATCH", "/api/v2/storerooms/{storeroom}/settings", "missing", in, 404, "/api/v2/storerooms/01JZZZZZZZZZZZZZZZZZZZZZZZ/settings", object{"lux": 50}},
		{"POST", "/api/v2/courses/{course:slug}/renumber", "missing", in, 404, "/api/v2/courses/nothing/renumber", nil},
		{"PATCH", "/api/v2/preferences", "bad", client, 422, "/api/v2/preferences", object{"language": "xx"}},
		{"POST", "/api/framework/courses/{course:slug}/topics/toggle", "missing", in, 404, "/api/framework/courses/nothing/topics/toggle", object{"topics": []int{1}}},
		{"PUT", "/api/framework/screens/{screen}/heartbeat", "no key", client, 401, "/api/framework/screens/desk7/heartbeat", object{"uptime": 1}},
		{"POST", "/api/framework/screens/{screen}/heartbeat", "no key", client, 401, "/api/framework/screens/desk7/heartbeat", nil},
		{"POST", "/api/framework/screens/{screen}/heartbeat", "another kind of name", screen, 404, "/api/framework/screens/desk-7/heartbeat", nil},
		{"POST", "/api/framework/screens/checksum", "no key", client, 401, "/api/framework/screens/checksum", nil},
	} {
		r.on(request.method, request.path).send(request.name, request.as, request.status, request.target, request.body)
	}
	for _, route := range [][2]string{
		{"GET", "/api/partners/devices/{device}"},
		{"GET", "/api/partners/credits/{credit}"},
		{"DELETE", "/api/partners/credits/{credit}"},
		{"GET", "/api/partners/rates/{currency}"},
	} {
		target := strings.NewReplacer("{device}", missing, "{credit}", "1", "{currency}", "eur").Replace(route[1])
		r.on(route[0], route[1]).send("no key", client, 401, "http://riverside.partners.example.com"+target, nil)
	}
	buyer := client.Create(factories.User, asCustomer)
	r.on("POST", "/api/profile/avatar").upload("customer", client.ActingAs(&buyer), 403, "/api/profile/avatar", nil, webtest.FakeImage("avatar", "me.png", 20, 20))
	photo := r.on("POST", "/api/v2/devices/{device}/photo")
	photo.upload("missing", in, 404, "/api/v2/devices/"+missing+"/photo", nil, webtest.FakeImage("photo", "front.png", 20, 10))
}
