package evidence_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/aitest"
	"go.laravel.com/feature"

	"app/agents"
	"app/database/factories"
	"app/features"
	"app/models"
)

func makers(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	desk := technician(t, client)
	northlight, devices := stock(t, client)
	client.Create(factories.Inspection, func(report *models.Inspection) {
		report.DeviceID, report.Inspector = devices[0].ID, "Sam Hill"
	})
	client.Create(factories.Maker, func(a *models.Maker) { a.Name, a.SortName, a.Country = "Small Phones", "Small", "NL" })

	list := r.on("GET", "/api/framework/makers")
	list.ok("all", desk, 200, "/api/framework/makers", nil)
	list.send("two columns", desk, 200, "/api/framework/makers?fields[makers]=id,name&page=1", nil)
	list.send("name ends with", desk, 200, "/api/framework/makers?filter[name]=works&fields[makers]=name", nil)
	list.send("two countries", desk, 200, "/api/framework/makers?filter[country]=GB|NL&fields[makers]=name&sort=-founded_on", nil)
	list.send("founded after", desk, 200, "/api/framework/makers?filter[founded]=>2000-01-01", nil)
	list.send("search in both", desk, 200, "/api/framework/makers?filter[search]=northlight&fields=name,website", nil)
	list.send("unknown field", desk, 400, "/api/framework/makers?fields[makers]=password", nil)
	list.send("unknown filter", desk, 400, "/api/framework/makers?filter[age]=3", nil)
	list.send("unknown sort", desk, 400, "/api/framework/makers?sort=age", nil)
	list.send("past the end", desk, 200, "/api/framework/makers?page=5", nil)

	show := r.on("GET", "/api/framework/makers/{maker}")
	show.ok("totals", desk, 200, "/api/framework/makers/1", nil)
	show.send("includes", desk, 200, "/api/framework/makers/1?include=inspections,devicesCount,inspectionsExists", nil)
	show.send("whether any is deployed", desk, 200, "/api/framework/makers/1?include=deployedExists", nil)
	show.send("newest device", desk, 200, "/api/framework/makers/1?include=recentDevices", nil)
	show.send("without devices", desk, 200, "/api/framework/makers/3", nil)
	show.send("unknown include", desk, 400, "/api/framework/makers/1?include=friends", nil)
	show.send("missing", desk, 404, "/api/framework/makers/99", nil)
	show.send("not a number", desk, 404, "/api/framework/makers/northlight", nil)

	deployed := r.on("GET", "/api/framework/makers/{maker}/deployed")
	first := deployed.ok("titles", desk, 200, "/api/framework/makers/1/deployed", nil)
	deployed.send("not modified", desk.WithHeader("If-None-Match", first.Header.Get("ETag")), 304, "/api/framework/makers/1/deployed", nil)
	deployed.send("none", desk, 200, "/api/framework/makers/3/deployed", nil)
	deployed.send("missing", desk, 404, "/api/framework/makers/99/deployed", nil)
	_ = northlight

	search := r.on("GET", "/api/framework/search/makers")
	search.ok("found", desk, 200, "/api/framework/search/makers?q=an", nil)
	search.send("from a country", desk, 200, "/api/framework/search/makers?q=an&country=GB", nil)
	search.send("nothing", desk, 200, "/api/framework/search/makers?q=zzz", nil)
	search.send("no terms", desk, 400, "/api/framework/search/makers", nil)
	search.send("too short", desk, 400, "/api/framework/search/makers?q=a", nil)
}

func coursesSynced(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := program(t, client)
	in := technician(t, client)
	client.Create(factories.Topic, func(topic *models.Topic) { topic.Name = "Networking" })
	client.Create(factories.Topic, func(topic *models.Topic) { topic.Name = "Billing" })

	kit := r.on("PUT", "/api/framework/courses/{course:slug}/devices")
	target := "/api/framework/courses/first-router/devices"
	kit.ok("one stays, one leaves, one arrives", in, 200, target, object{"devices": object{
		devices[0].ID.String(): object{"position": 3},
		devices[3].ID.String(): object{"position": 1, "instructions": "Load the paper first"},
	}})
	kit.send("nothing left", in, 200, target, object{"devices": object{}})
	kit.send("no position", in, 422, target, object{"devices": object{devices[0].ID.String(): object{"instructions": "x"}}})
	kit.send("not a key", in, 422, target, object{"devices": object{"one": object{"position": 1}}})
	kit.send("empty body", in, 422, target, object{})
	kit.send("missing course", in, 404, "/api/framework/courses/nope/devices", object{"devices": object{}})

	toggle := r.on("POST", "/api/framework/courses/{course:slug}/topics/toggle")
	target = "/api/framework/courses/first-router/topics/toggle"
	toggle.ok("on", in, 200, target, object{"topics": []int{1, 2}})
	toggle.send("off", in, 200, target, object{"topics": []int{1}})
	toggle.send("unknown topic", in, 422, target, object{"topics": []int{1, 9}})
	toggle.send("none", in, 422, target, object{"topics": []int{}})
}

func uploads(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	in := technician(t, client)

	ask := r.on("POST", "/api/framework/uploads")
	link := ask.ok("signed", in, 200, "/api/framework/uploads", object{"name": "scan.tif", "type": "image/tiff"})
	ask.send("wrong kind", in, 422, "/api/framework/uploads", object{"name": "scan.gif", "type": "text/html"})
	ask.send("empty body", in, 422, "/api/framework/uploads", object{})

	put := r.on("PUT", "/storage/private/local/{path...}")
	signed, err := url.Parse(textAt(link, "url"))
	must(t, err)
	put.raw("signed upload", client, 204, signed.RequestURI(), "image/tiff", "II*")
	put.raw("another type", client, 403, signed.RequestURI(), "text/plain", "II*")
	put.raw("unsigned", client, 404, signed.Path, "image/tiff", "II*")
}

// files are the routes that Laravel adds for the disks of an application.
func files(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	private, public := client.Disk("local"), client.Disk("public")
	must(t, private.Put(client.Context(), "invoices/2026-0007.txt", []byte("Total: 10.00")))
	must(t, public.Put(client.Context(), "logo.txt", []byte("Helpdesk")))
	dated(t, r, client, "local", "invoices/2026-0007.txt")
	dated(t, r, client, "public", "logo.txt")
	link := func(link string, err error) string {
		must(t, err)

		return link
	}

	hidden := r.on("GET", "/storage/private/local/{path...}")
	hidden.ok("signed", client, 200, link(private.TemporaryURL(client.Context(), "invoices/2026-0007.txt", time.Minute)), nil)
	hidden.send("unsigned", client, 404, "/storage/private/local/invoices/2026-0007.txt", nil)

	open := r.on("GET", "/storage/{path...}")
	open.ok("open to everybody", client, 200, "/storage/logo.txt", nil)
	open.send("missing", client, 404, "/storage/nothing.txt", nil)

	upload, err := public.TemporaryUploadURL(client.Context(), "banner.txt", time.Minute)
	put := r.on("PUT", "/storage/{path...}")
	put.raw("signed upload", client, 204, link(upload.URL, err), "text/plain", "Closed on Friday")
	put.raw("unsigned", client, 404, "/storage/banner.txt", "text/plain", "Closed on Friday")
}

func voiceGuides(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	must(t, client.Disk("local").Put(client.Context(), "guides/en/line 1/intro.mp3", []byte("ID3 pretend audio")))
	must(t, client.Disk("local").Put(client.Context(), "guides/en/notes.draft", []byte("x")))
	must(t, client.Disk("local").Put(client.Context(), "transcripts/en.txt", []byte("Welcome.\nPress one.\n")))

	dated(t, r, client, "local", "guides/en/line 1/intro.mp3")

	guide := r.on("GET", "/api/framework/guides/{path...}")
	guide.ok("audio", client, 200, "/api/framework/guides/en/line%201/intro.mp3", nil)
	guide.send("part of it", client.WithHeader("Range", "bytes=4-10"), 206, "/api/framework/guides/en/line%201/intro.mp3", nil)
	guide.send("a draft", client, 403, "/api/framework/guides/en/notes.draft", nil)
	guide.send("out of the guides", client, 404, "/api/framework/guides/en/%2e%2e/%2e%2e/transcripts/en.txt", nil)
	guide.send("missing", client, 404, "/api/framework/guides/en/none.mp3", nil)

	transcript := r.on("GET", "/api/framework/transcripts/{language}")
	transcript.ok("text", client, 200, "/api/framework/transcripts/en", nil)
	transcript.record("captions", 200, "/api/framework/transcripts/en", nil, client.WithHeader("Accept", "text/vtt").Get("/api/framework/transcripts/en"))
	transcript.send("missing", client, 404, "/api/framework/transcripts/xx", nil)

	feature.Fake(client.Context(), features.VoiceGuides, false)
	guide.send("switched off", client, 400, "/api/framework/guides/en/line%201/intro.mp3", nil)
	transcript.send("switched off", client, 400, "/api/framework/transcripts/en", nil)
}

func precognition(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))

	store := r.on("POST", "/api/framework/registrations")
	least := object{
		"name": "New Customer", "email": "New@example.com", "password": "Correct-Horse-9", "handle": "newby",
		"born_on": "1990-05-17", "plan": "personal",
	}
	check := client.WithPrecognition()
	store.send("checked ahead, right", check, 204, "/api/framework/registrations", least)
	store.send("checked ahead, one field", check.WithHeader("Precognition-Validate-Only", "email"), 422, "/api/framework/registrations", object{"email": "mem@example.com"})
	store.send("checked ahead, one good field", check.WithHeader("Precognition-Validate-Only", "handle"), 204, "/api/framework/registrations", object{"handle": "newby"})
	store.send("checked ahead, wrong", check, 422, "/api/framework/registrations", object{})
	r.on("POST", "/api/v2/registrations").send("checked ahead where that is not possible", check, 400, "/api/v2/registrations", object{})
	store.ok("stored", client, 201, "/api/framework/registrations", least)
	store.send("wrong", client, 422, "/api/framework/registrations", object{})
}

func questions(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	customer := client.Create(factories.User, asCustomer, named("Kim Vale", "mem@example.com"))
	in := client.ActingAs(&customer)
	fake := aitest.New(client).PreventStrayPrompts()
	asked := object{"question": "Why is the light red?"}

	ask := r.on("POST", "/api/framework/questions")
	fake.Respond(aitest.Text("The line is down."))
	ask.ok("answered", in, 200, "/api/framework/questions", asked)
	ask.send("no question", in, 422, "/api/framework/questions", object{})
	fake.Respond(aitest.Overloaded())
	ask.send("the model is overloaded", in, 503, "/api/framework/questions", asked)

	stream := r.on("POST", "/api/framework/questions/stream")
	fake.Respond(aitest.Text("The line is down."))
	stream.ok("streamed", in, 200, "/api/framework/questions/stream", asked)
	stream.send("no question", in, 422, "/api/framework/questions/stream", object{})

	suggest := r.on("POST", "/api/framework/questions/suggestions")
	fake.Respond(aitest.Structured(agents.Suggestion{Team: "First line", Minutes: 10, Articles: []string{"reset-a-router"}}))
	suggest.ok("structured", in, 200, "/api/framework/questions/suggestions", asked)
	suggest.send("no question", in, 422, "/api/framework/questions/suggestions", object{})

	vercel := r.on("POST", "/api/framework/questions/vercel")
	fake.Respond(aitest.Text("The line is down."))
	vercel.ok("streamed", in, 200, "/api/framework/questions/vercel", asked)
	vercel.send("no question", in, 422, "/api/framework/questions/vercel", object{})

	agui := r.on("POST", "/api/framework/questions/agui")
	fake.Respond(aitest.Text("The line is down."))
	agui.ok("streamed", in, 200, "/api/framework/questions/agui", with(asked, object{"threadId": "thread-1", "runId": "run-1"}))
	agui.send("no ids", in, 422, "/api/framework/questions/agui", asked)
}

func screens(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	screen := client.WithHeader("X-Screen-Key", "desk-7")

	me := r.on("GET", "/api/framework/screens/me")
	me.send("known key without an account", screen, 401, "/api/framework/screens/me", nil)
	client.Create(factories.User, asCustomer, named("Desk 7", "desk@example.com"), func(user *models.User) { user.Screen = true })
	me.ok("key in a header", screen, 200, "/api/framework/screens/me", nil)
	me.send("key in the query", client, 200, "/api/framework/screens/me?screen_key=desk-7", nil)
	me.send("unknown key", client.WithHeader("X-Screen-Key", "desk-8"), 401, "/api/framework/screens/me", nil)
	me.send("no key", client, 401, "/api/framework/screens/me", nil)

	greeting := r.on("GET", "/api/framework/screens/greeting")
	greeting.ok("a screen", screen, 200, "/api/framework/screens/greeting", nil)
	greeting.send("anybody", client, 200, "/api/framework/screens/greeting", nil)

	r.on("PUT", "/api/framework/screens/{screen}/heartbeat").ok("readings", screen, 200, "/api/framework/screens/desk7/heartbeat", object{"uptime": 3600, "load": 0.5})
	beat := r.on("PUT", "/api/framework/screens/{screen}/heartbeat")
	beat.send("not numbers", screen, 400, "/api/framework/screens/desk7/heartbeat", object{"uptime": "long"})
	beat.send("no body", screen, 400, "/api/framework/screens/desk7/heartbeat", nil)
	beat.send("another kind of name", screen, 404, "/api/framework/screens/desk-7/heartbeat", object{})
	r.on("POST", "/api/framework/screens/{screen}/heartbeat").ok("old screens", screen, 204, "/api/framework/screens/desk7/heartbeat", nil)

	for _, method := range []string{"GET", "POST", "DELETE"} {
		mirror := r.on(method, "/api/framework/screens/mirror")
		mirror.ok("mirrored", client, 200, "/api/framework/screens/mirror", nil)
	}
	mirror := r.on("POST", "/api/framework/screens/mirror")
	mirror.raw("text", client.WithHeader("X-Requested-With", "XMLHttpRequest"), 200, "/api/framework/screens/mirror", "text/plain", "a longer piece of text")
	mirror.raw("too large", client, 413, "/api/framework/screens/mirror", "text/plain", strings.Repeat("x", 65))

	firmware := r.on("GET", "/api/framework/screens/firmware")
	firmware.ok("newer", client, 200, "/api/framework/screens/firmware?current=4.1.0", nil)
	firmware.send("the same", client, 304, "/api/framework/screens/firmware?current=4.2.0", nil)
	firmware.send("not told", client, 400, "/api/framework/screens/firmware", nil)
	r.on("POST", "/api/framework/screens/checksum").raw("bytes", screen, 202, "/api/framework/screens/checksum", "application/octet-stream", "0123456789")
}
