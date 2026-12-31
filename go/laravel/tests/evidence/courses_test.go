package evidence_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/features"
	"app/models"
	"app/training"
)

// program plans three courses, the first with devices and slots.
func program(t *testing.T, client *laraveltest.Client) ([]models.Course, []models.Device) {
	t.Helper()
	_, devices := stock(t, client)
	planned := []models.Course{
		{Slug: "first-router", Title: "Your First Router", Stage: models.StageOpen, StartsOn: *day(2026, time.November, 1), EndsOn: *day(2027, time.March, 1), Summary: new("Cables & lights")},
		{Slug: "phone-basics", Title: "Phone Basics", Stage: models.StageAnnounced, StartsOn: *day(2027, time.February, 1), EndsOn: *day(2027, time.May, 1)},
		{Slug: "old-printers", Title: "Old Printers", Stage: models.StageClosed, StartsOn: *day(2026, time.November, 1), EndsOn: *day(2026, time.November, 30)},
	}
	for i := range planned {
		must(t, model.Create(client.Context(), &planned[i]))
	}
	must(t, model.AttachWith(client.Context(), &planned[0], map[any]db.Values{
		devices[0].ID: {"position": 1, "instructions": "Plug it in first."},
		devices[1].ID: {"position": 2},
	}, "devices"))

	return planned, devices
}

func slot(client *laraveltest.Client, course models.Course, starts time.Time, capacity int) models.Slot {
	return client.Create(factories.Slot, func(slot *models.Slot) {
		slot.CourseID, slot.StartsAt, slot.Capacity = course.ID, starts, capacity
	})
}

func coursesRead(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	planned, _ := program(t, client)
	first := slot(client, planned[0], opening.AddDate(0, 0, 1), 10)
	client.Create(factories.Booking, func(b *models.Booking) {
		b.SlotID, b.Seats, b.Name, b.Email = first.ID, 4, "Robin Vale", "v@example.com"
	})
	topic := client.Create(factories.Topic, func(topic *models.Topic) { topic.Name = "Networking" })
	must(t, model.AttachTo(client.Context(), &planned[0], "topics", topic.ID))

	list := r.on("GET", "/api/v2/courses")
	list.ok("open by default", client, 200, "/api/v2/courses", nil)
	list.send("closed ones", client, 200, "/api/v2/courses?where[stage]=closed", nil)
	list.send("title and order", client, 200, "/api/v2/courses?where[stage]=announced&where[title]=phone&order_by=-starts", nil)
	list.send("ignored value", client, 200, "/api/v2/courses?where[title]=any", nil)
	list.send("everything included", client, 200, "/api/v2/courses?with=topics|opening|customers", nil)
	list.send("query that does not parse", client, 400, "/api/v2/courses?with=topics;opening", nil)
	list.send("unknown filter is ignored", client, 200, "/api/v2/courses?where[colour]=red", nil)
	list.send("unknown stage", client, 400, "/api/v2/courses?where[stage]=postponed", nil)
	list.send("unknown sort", client, 400, "/api/v2/courses?order_by=title", nil)
	list.send("unknown include", client, 400, "/api/v2/courses?with=devices", nil)
	list.send("a query that is not UTF-8", client, 400, "/api/v2/courses?where[stage]=%ff", nil)

	show := r.on("GET", "/api/v2/courses/{course:slug}")
	seen := show.ok("with devices", client, 200, "/api/v2/courses/first-router", nil)
	show.send("without devices", client, 200, "/api/v2/courses/phone-basics", nil)
	show.send("not modified", client.WithHeader("If-None-Match", seen.Header.Get("ETag")), 304, "/api/v2/courses/first-router", nil)
	show.send("missing", client, 404, "/api/v2/courses/nope", nil)

	flyer := r.on("GET", "/api/v2/courses/{course:slug}/flyer")
	flyer.ok("page", client, 200, "/api/v2/courses/first-router/flyer", nil)
	flyer.send("missing", client, 404, "/api/v2/courses/nope/flyer", nil)

	suspended := client.Create(factories.User, func(user *models.User) {
		user.Role, user.SuspendedAt = models.RoleTechnician, new(client.Now())
	})
	show.send("a suspended technician sees what guests see", client.ActingAs(&suspended), 200, "/api/v2/courses/first-router", nil)
}

func customerPages(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	program(t, client)
	dutch := client.WithHeader("Accept-Language", "nl")

	calendar := r.on("GET", "/api/v2/calendar/{year?}/{month?}")
	calendar.ok("this year", client, 200, "/api/v2/calendar", nil)
	calendar.send("a year", client, 200, "/api/v2/calendar/2027", nil)
	calendar.send("a month", client, 200, "/api/v2/calendar/2027/2", nil)
	calendar.send("nothing opens", client, 200, "/api/v2/calendar/2027/12", nil)
	calendar.send("no such month", client, 404, "/api/v2/calendar/2027/13", nil)
	calendar.send("another century", client, 404, "/api/v2/calendar/1999", nil)

	r.on("GET", "/api/v2/hours").ok("week", client, 200, "/api/v2/hours", nil)
	languages := r.on("GET", "/api/v2/languages")
	languages.ok("first page", client, 200, "/api/v2/languages", nil)
	languages.send("last page, in Dutch", dutch, 200, "/api/v2/languages?page=3", nil)
	languages.send("past the end", client, 200, "/api/v2/languages?page=4", nil)
	languages.send("not a page", client, 200, "/api/v2/languages?page=x", nil)
	feed := r.on("GET", "/api/v2/languages/feed")
	feed.ok("first page", client, 200, "/api/v2/languages/feed", nil)
	feed.send("last page", client, 200, "/api/v2/languages/feed?page=3", nil)

	station := httpclienttest.New(client)
	carrier := r.on("GET", "/api/v2/carrier")
	station.Respond("status.example.com/*", httpclienttest.NewSequence(
		httpclienttest.JSON(object{"region": "north", "lines": "up"}),
		httpclienttest.JSON(object{"error": "unknown region"}).WithStatus(422),
		httpclienttest.Text("maintenance").WithStatus(503),
		httpclienttest.FailedConnection(),
	))
	carrier.given("the carrier answers: 200 {\"region\":\"north\",\"lines\":\"up\"}").ok("passed on", client, 200, "/api/v2/carrier?region=north", nil)
	carrier.given("the carrier answers: 422 {\"error\":\"unknown region\"}").send("refused upstream", client, 422, "/api/v2/carrier?region=moon", nil)
	carrier.given("the carrier answers: 503").send("upstream is down", client, 503, "/api/v2/carrier", nil)
	carrier.given("the carrier cannot be reached").send("no answer", client, 502, "/api/v2/carrier", nil)
}

func cookies(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	show := r.on("GET", "/api/v2/preferences")
	show.send("nothing chosen", client.NewBrowser(), 204, "/api/v2/preferences", nil)

	for _, method := range []string{"PUT", "PATCH"} {
		r.on(method, "/api/v2/preferences").ok("chosen", client.NewBrowser(), 200, "/api/v2/preferences", object{"language": "nl", "contrast": "high"})
	}
	update := r.on("PUT", "/api/v2/preferences")
	update.send("least", client.NewBrowser(), 200, "/api/v2/preferences", object{"language": "en"})
	update.send("unknown language", client.NewBrowser(), 422, "/api/v2/preferences", object{"language": "fr", "contrast": "extreme"})
	update.send("empty body", client.NewBrowser(), 422, "/api/v2/preferences", object{})

	browser := client.NewBrowser().WithHeader("Cookie", "helpdesk_language=nl; helpdesk_contrast=high")
	show.ok("chosen", browser, 200, "/api/v2/preferences", nil)
	show.send("only the language", client.NewBrowser().WithHeader("Cookie", "helpdesk_language=en"), 200, "/api/v2/preferences", nil)
	show.send("a language that we do not have", client.NewBrowser().WithHeader("Cookie", "helpdesk_language=fr"), 204, "/api/v2/preferences", nil)
	show.send("a cookie that is not UTF-8", client.NewBrowser().WithHeader("Cookie", "helpdesk_language=%ff"), 204, "/api/v2/preferences", nil)
	r.on("DELETE", "/api/v2/preferences").ok("forgotten", browser, 204, "/api/v2/preferences", nil)
	r.on("POST", "/api/v2/preferences").send("a POST that says it is a DELETE", browser.WithHeader("X-HTTP-Method-Override", "DELETE"), 204, "/api/v2/preferences", nil)
}

func feedbackForms(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	dutch := client.WithHeader("Accept-Language", "nl")

	store := r.on("POST", "/api/v2/feedback")
	store.form("least", client, 201, "/api/v2/feedback", url.Values{"score": {"8"}, "course[on]": {"2026-11-30"}, "consent": {"on"}})
	store.form("every field, in Dutch", dutch, 201, "/api/v2/feedback", url.Values{
		"name": {" Sam "}, "score": {"10"}, "course[on]": {"2026-11-30"}, "course[seats]": {"3"},
		"liked[]": {"trainer", "lunch"}, "answers[pace]": {"clear"}, "consent": {"1"},
	})
	store.ok("as JSON", client, 201, "/api/v2/feedback", object{"score": 1, "course": object{"on": "2026-11-30", "seats": 2}, "consent": true, "answers": object{"pace": "slow"}})
	store.form("nothing right, in Dutch", dutch, 422, "/api/v2/feedback", url.Values{"score": {"11"}, "course[on]": {"soon"}, "consent": {"no"}})
	store.form("empty, in Dutch", dutch, 422, "/api/v2/feedback", url.Values{})
	store.form("empty", client, 422, "/api/v2/feedback", url.Values{})
	store.form("wrong types", client, 422, "/api/v2/feedback", url.Values{"score": {"many"}, "course": {"x"}})
}

func booking(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	planned, _ := program(t, client)
	tomorrow := opening.AddDate(0, 0, 1)
	open := slot(client, planned[0], tomorrow, 10)
	past := slot(client, planned[0], opening.Add(-time.Hour), 10)
	closed := slot(client, planned[2], tomorrow, 10)
	large := slot(client, planned[0], tomorrow, 100)
	from := func(ip string) *laraveltest.Client { return client.NewBrowser().WithIP(ip) }

	store := r.on("POST", "/api/v2/bookings")
	order := func(slot models.Slot, seats int, email string) object {
		return object{"slot_id": slot.ID, "name": "Robin Vale", "email": email, "email_again": email, "seats": seats}
	}
	store.ok("least", from("192.0.2.1"), 201, "/api/v2/bookings", order(open, 6, "a@example.com"))
	customer := client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))
	store.send("a customer, with a phone", client.ActingAs(&customer), 201, "/api/v2/bookings", with(order(open, 1, "B@example.com"), object{"phone": "+44 7700 900123"}))
	store.send("three places left", from("192.0.2.1"), 409, "/api/v2/bookings", order(open, 4, "c@example.com"))
	store.send("three places left, in Dutch", from("192.0.2.1").WithHeader("Accept-Language", "nl"), 409, "/api/v2/bookings", order(open, 4, "c@example.com"))
	store.send("closed", from("192.0.2.1"), 410, "/api/v2/bookings", order(closed, 1, "d@example.com"))
	store.send("already started", from("192.0.2.1"), 410, "/api/v2/bookings", order(past, 1, "d@example.com"))
	store.send("group before ten", from("192.0.2.1"), 503, "/api/v2/bookings", order(large, 15, "e@example.com"))
	store.send("unknown slot", from("192.0.2.1"), 404, "/api/v2/bookings", with(order(open, 1, "e@example.com"), object{"slot_id": 99}))

	store.send("large group without a company", from("192.0.2.2"), 422, "/api/v2/bookings", order(large, 21, "f@example.com"))
	store.send("nothing right", from("192.0.2.2"), 422, "/api/v2/bookings", object{
		"slot_id": 1, "name": "V", "email": "f", "email_again": "g", "phone": "06", "seats": 31,
		"company": object{"staff_from": 8, "staff_to": 7},
	})
	store.send("empty body", from("192.0.2.2"), 422, "/api/v2/bookings", object{})
	store.send("wrong types", from("192.0.2.2"), 422, "/api/v2/bookings", object{"slot_id": "x", "seats": 1.5, "name": []int{1}, "company": "Oak"})

	client.TravelTo(opening.Add(time.Hour))
	store.send("a company", from("192.0.2.2"), 201, "/api/v2/bookings", with(order(large, 30, "f@example.com"), object{
		"company": object{"name": "Oak", "staff_from": 7, "staff_to": 7},
	}))
	must(t, cache.Put(client.Context(), training.HoldKey(open.ID), training.Holding{User: customer.ID, Until: opening.Add(2 * time.Hour)}, time.Hour))
	store.given("a customer holds slot 1 for two hours").send("held for somebody else", from("192.0.2.2"), 409, "/api/v2/bookings", order(open, 1, "g@example.com"))

	for range 5 {
		from("192.0.2.9").PostJSON("/api/v2/bookings", order(closed, 1, "again@example.com"))
	}
	store.send("the same address too often", from("192.0.2.9"), 429, "/api/v2/bookings", order(closed, 1, "again@example.com"))
	for range 8 {
		from("192.0.2.10").PostJSON("/api/v2/bookings", object{})
	}
	store.send("too many requests", from("192.0.2.10"), 429, "/api/v2/bookings", object{})
	store.given("a customer holds slot 1 for two hours").send("held for the customer who books", client.ActingAs(&customer), 201, "/api/v2/bookings", order(open, 1, "h@example.com"))
}

func bookingLinks(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	planned, _ := program(t, client)
	owner := client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))
	other := client.Create(factories.User, asCustomer)
	tomorrow := slot(client, planned[0], opening.AddDate(0, 0, 1), 10)
	made := client.Create(factories.Booking, func(b *models.Booking) {
		b.SlotID = tomorrow.ID
		b.UserID, b.Name, b.Email = &owner.ID, "Kim Vale", "mem@example.com"
	})
	in := client.ActingAs(&owner)

	links := r.on("POST", "/api/v2/bookings/{booking}/links")
	links.ok("made", in, 201, "/api/v2/bookings/"+made.ID+"/links", nil)
	links.send("of somebody else", client.ActingAs(&other), 403, "/api/v2/bookings/"+made.ID+"/links", nil)
	links.send("missing", in, 404, "/api/v2/bookings/01JZZZZZZZZZZZZZZZZZZZZZZZ/links", nil)

	guest := client.NewBrowser()
	show := r.on("GET", "/api/v2/bookings/{booking}")
	details := client.SignedRoute("v2.bookings.show", made)
	show.ok("signed", guest, 200, details, nil)
	show.send("with an ignored parameter", guest, 200, details+"&utm_source=mail", nil)
	show.send("with another parameter", guest, 403, details+"&admin=1", nil)
	show.send("unsigned", guest, 403, "/api/v2/bookings/"+made.ID, nil)

	ticket := r.on("GET", "/api/v2/bookings/{booking}/pass")
	link := client.TemporarySignedRoute("v2.bookings.pass", time.Hour, made)
	ticket.ok("signed", guest, 200, link, nil)
	feature.Fake(client.Context(), features.PassLayout, "compact")
	ticket.given("the passes are made in the compact layout").send("compact", guest, 200, link, nil)
	client.TravelTo(opening.Add(2 * time.Hour))
	ticket.send("expired", guest, 403, link, nil)
	client.TravelTo(opening)
	must(t, model.Update(client.Context(), &made, db.Values{"status": models.BookingCancelled}))
	ticket.send("cancelled", guest, 410, link, nil)
}

func holds(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	planned, _ := program(t, client)
	slot(client, planned[0], opening.AddDate(0, 0, 1), 10)

	first, second := client.Create(factories.User, asCustomer), client.Create(factories.User, asCustomer)
	in := client.ActingAs(&first)

	hold := r.on("POST", "/api/v2/slots/{slot}/hold")
	hold.ok("a quarter", in, 202, "/api/v2/slots/1/hold", object{"minutes": 15})
	hold.send("wrong type", in, 422, "/api/v2/slots/1/hold", object{"minutes": "long"})
	hold.send("the desk is busy", client.ActingAs(&second), 429, "/api/v2/slots/1/hold", nil)
	client.TravelTo(opening.Add(2 * time.Minute))
	hold.send("no body", in, 202, "/api/v2/slots/1/hold", nil)
	hold.send("missing", in, 404, "/api/v2/slots/9/hold", nil)
	client.TravelTo(opening.Add(4 * time.Minute))
	hold.send("held for somebody else", client.ActingAs(&second), 409, "/api/v2/slots/1/hold", nil)
}

func liveStreams(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	planned, _ := program(t, client)
	first := slot(client, planned[0], opening.AddDate(0, 0, 1), 10)
	slot(client, planned[0], opening.AddDate(0, 0, 2), 10)
	client.Create(factories.Booking, func(b *models.Booking) { b.SlotID, b.Seats = first.ID, 4 })
	client.Create(factories.Booking, func(b *models.Booking) { b.SlotID, b.Seats, b.Status = first.ID, 5, models.BookingCancelled })
	storeroom := client.Create(factories.Storeroom)
	stream := func(e *endpoint, name string, as *laraveltest.Client, status int, target string) {
		t.Helper()
		e.record(name, status, target, nil, as.WithHeader("Accept", "text/event-stream").Get(target))
	}

	slots := r.on("GET", "/api/v2/live/slots")
	stream(slots, "from the start", client, 200, "/api/v2/live/slots")
	stream(slots, "resumed", client.WithHeader("Last-Event-ID", "1"), 200, "/api/v2/live/slots")
	slots.send("cannot read events", client, 406, "/api/v2/live/slots", nil)
	stream(r.on("GET", "/api/v2/live/announcements"), "both", client, 200, "/api/v2/live/announcements")
	climate := r.on("GET", "/api/v2/live/storerooms/{storeroom}/climate")
	in := technician(t, client)
	stream(climate, "guest", client, 401, "/api/v2/live/storerooms/"+storeroom.ID+"/climate")
	stream(climate, "wrong scope", in.WithScopes("other"), 403, "/api/v2/live/storerooms/"+storeroom.ID+"/climate")
	stream(climate, "customer", asBuyer(client), 403, "/api/v2/live/storerooms/"+storeroom.ID+"/climate")
	stream(climate, "one reading", in, 200, "/api/v2/live/storerooms/"+storeroom.ID+"/climate")
	stream(climate, "missing", in, 404, "/api/v2/live/storerooms/01JZZZZZZZZZZZZZZZZZZZZZZZ/climate")
}

func exports(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	desk := technician(t, client)
	export := r.on("GET", "/api/v2/devices/export")
	export.send("nothing", desk, 200, "/api/v2/devices/export", nil)
	stock(t, client)
	export.ok("as JSON", desk, 200, "/api/v2/devices/export", nil)
	export.record("as CSV", 200, "/api/v2/devices/export", nil, desk.WithHeader("Accept", "text/csv").Get("/api/v2/devices/export"))
	export.record("as XML", 406, "/api/v2/devices/export", nil, desk.WithHeader("Accept", "application/xml").Get("/api/v2/devices/export"))
}

func coursesRenumbered(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	program(t, client)
	in := technician(t, client)

	renumber := r.on("POST", "/api/v2/courses/{course:slug}/renumber")
	renumber.ok("numbered", in, 200, "/api/v2/courses/first-router/renumber", nil)
	lock := cache.Lock("renumber:first-router", time.Minute)
	if held, err := lock.Acquire(client.Context()); err != nil || !held {
		t.Fatal("the lock was not free", err)
	}
	renumber.given("another process renumbers this course").send("somebody else is busy", in, 423, "/api/v2/courses/first-router/renumber", nil)
}
