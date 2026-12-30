package evidence_test

import (
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func day(year int, month time.Month, d int) *date.Date {
	return &date.Date{Year: year, Month: month, Day: d}
}

// stock fills the helpdesk with five devices by two makers.
func stock(t *testing.T, client *laraveltest.Client) (models.Maker, []models.Device) {
	t.Helper()
	northlight := client.Create(factories.Maker, func(a *models.Maker) {
		a.Name, a.SortName, a.ClosedOn = "Northlight Networks", "Northlight", day(2020, time.July, 29)
		a.Website = new("https://northlight.example.com")
	})
	harbour := client.Create(factories.Maker, func(a *models.Maker) {
		a.Name, a.SortName, a.Country, a.FoundedOn = "Harbour Print", "Harbour", "GB", *day(2003, time.January, 10)
	})

	devices := []models.Device{
		{MakerID: northlight.ID, SerialNumber: "2024.S1", Name: "Front desk router", Kind: models.Router, ReplacementValue: numeric.MustParse("825.50"), Colors: models.Colors{"#f4b400", "#6b8e23"}, InService: true, PurchasedOn: day(2024, time.March, 1)},
		{MakerID: northlight.ID, SerialNumber: "2024.A2", Name: "Back office router", Kind: models.Router, ReplacementValue: numeric.FromInt(610), InService: true},
		{MakerID: northlight.ID, SerialNumber: "2025.P3", Name: "Reception phone", Kind: models.Phone, ReplacementValue: numeric.FromInt(240)},
		{MakerID: harbour.ID, SerialNumber: "2025.H4", Name: "Label printer", Kind: models.Printer, ReplacementValue: numeric.FromInt(310), InService: true},
		{MakerID: harbour.ID, SerialNumber: "2026.H5", Name: "Photo printer", Kind: models.Printer, ReplacementValue: numeric.FromInt(190)},
	}
	for i := range devices {
		devices[i].Dimensions = models.Dimensions{HeightCm: 60 + float64(i)*10.5, WidthCm: 45 + float64(i)*5}
		must(t, model.Create(client.Context(), &devices[i]))
	}

	return northlight, devices
}

func firstVersion(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	desk := technician(t, client)
	stock(t, client)

	list := r.on("GET", "/api/v1/devices")
	list.ok("first page", desk, 200, "/api/v1/devices", nil)
	list.send("second page of a filter", desk, 200, "/api/v1/devices?kind=router&per_page=1&p=2", nil)
	list.send("past the last page", desk, 200, "/api/v1/devices?p=9", nil)
	list.send("page size out of range", desk, 200, "/api/v1/devices?per_page=0", nil)
	list.send("wrong types", desk, 200, "/api/v1/devices?per_page=many", nil)

	show := r.on("GET", "/api/v1/devices/{serial}")
	show.ok("found", desk, 200, "/api/v1/devices/2024.S1", nil)
	show.send("missing", desk, 404, "/api/v1/devices/2000.X", nil)

	r.on("GET", "/api/v1/routers").ok("moved", desk, 301, "/api/v1/routers", nil)
	r.on("GET", "/api/v1/courses/{year}").ok("moved", desk, 302, "/api/v1/courses/2026", nil)
}

func devicesRead(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	desk := technician(t, client)
	_, devices := stock(t, client)
	topic := client.Create(factories.Topic, func(topic *models.Topic) { topic.Name = "Networking" })
	must(t, model.AttachTo(client.Context(), &devices[0], "topics", topic.ID))

	list := r.on("GET", "/api/v2/devices")
	first := list.ok("first page", desk, 200, "/api/v2/devices", nil)
	next := textAt(first, "next_cursor")
	list.send("next page", desk, 200, "/api/v2/devices?cursor="+url.QueryEscape(next), nil)
	list.send("several media, descending", desk, 200, "/api/v2/devices?kind[]=router&kind[]=phone&order=desc&per_page=3", nil)
	list.send("by topic, in use", desk, 200, "/api/v2/devices?topic=Networking&in_service=1", nil)
	list.send("nothing found", desk, 200, "/api/v2/devices?topic=Billing", nil)
	list.send("unknown kind", desk, 200, "/api/v2/devices?kind[]=lava", nil)
	list.send("page size too large", desk, 200, "/api/v2/devices?per_page=101", nil)
	list.send("largest page", desk, 200, "/api/v2/devices?per_page=100&topic=Networking", nil)
	list.send("unknown order", desk, 400, "/api/v2/devices?order=sideways", nil)
	list.send("damaged cursor", desk, 200, "/api/v2/devices?cursor=abc", nil)
	list.send("pinned to an older revision", desk.WithHeader("Helpdesk-Version", "2026-06-01"), 200, "/api/v2/devices?topic=Billing", nil)
	list.send("unknown revision", desk.WithHeader("Helpdesk-Version", "2020-01-01"), 400, "/api/v2/devices", nil)

	show := r.on("GET", "/api/v2/devices/{device}")
	show.ok("bare", desk, 200, "/api/v2/devices/"+devices[1].ID.String(), nil)

	storeroom := client.Create(factories.Storeroom, func(storeroom *models.Storeroom) { storeroom.Name = "Ground floor" })
	devices[0].StoreroomID = &storeroom.ID
	must(t, model.Save(client.Context(), &devices[0]))
	for _, grade := range []int{2, 4} {
		client.Create(factories.Inspection, func(report *models.Inspection) {
			report.DeviceID, report.Grade, report.Inspector = devices[0].ID, grade, "Sam Hill"
		})
	}
	client.Create(factories.Loan, func(loan *models.Loan) { loan.DeviceID, loan.Borrower = devices[0].ID, "Garden Centre" })
	show.send("everything loaded", desk, 200, "/api/v2/devices/"+devices[0].ID.String(), nil)
	show.send("missing", desk, 404, "/api/v2/devices/019b0000-0000-7000-8000-000000000000", nil)
	show.send("not a UUID", desk, 404, "/api/v2/devices/1", nil)
	show.send("missing, in Dutch", desk.WithHeader("Accept-Language", "nl-BE,nl;q=0.8"), 404, "/api/v2/devices/019b0000-0000-7000-8000-000000000000", nil)

	r.on("OPTIONS", "/api/v2/devices").ok("options", desk, 204, "/api/v2/devices", nil)
	preflight := desk.WithHeader("Origin", "https://app.example.com").WithHeader("Access-Control-Request-Method", "POST")
	r.on("OPTIONS", "/api/v2/devices").send("preflight", preflight, 204, "/api/v2/devices", nil)
	list.send("from another origin", desk.WithHeader("Origin", "https://app.example.com"), 200, "/api/v2/devices?topic=Billing", nil)
}

func devicesLookup(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	desk := technician(t, client)
	stock(t, client)

	lookup := r.on("POST", "/api/v2/devices/lookup")
	first := lookup.ok("by terms", desk, 200, "/api/v2/devices/lookup", object{"terms": []string{"router", " label "}, "per_page": 1})
	lookup.send("next page", desk, 200, "/api/v2/devices/lookup", object{
		"terms": []string{"router", " label "}, "per_page": 1, "cursor": textAt(first, "next_cursor"),
	})
	lookup.send("empty body", desk, 200, "/api/v2/devices/lookup", object{})
	lookup.send("no body", desk, 200, "/api/v2/devices/lookup", nil)
	lookup.form("as a form", desk, 200, "/api/v2/devices/lookup", url.Values{"terms[]": {"back office"}, "per_page": {"5"}})
	lookup.send("damaged cursor", desk, 422, "/api/v2/devices/lookup", object{"cursor": "?"})
	lookup.send("wrong types", desk, 422, "/api/v2/devices/lookup", object{"terms": "router", "per_page": "x"})
	lookup.raw("not JSON", desk, 400, "/api/v2/devices/lookup", "application/json", `{"terms":`)
}

func devicesWritten(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	maker, devices := stock(t, client)
	in := technician(t, client)
	customer := client.Create(factories.User, asCustomer)

	store := r.on("POST", "/api/v2/devices")
	least := object{
		"maker_id": maker.ID, "serial_number": "2026.n1", "name": "Meeting room router",
		"kind": "router", "replacement_value": "120.25", "height_cm": 50.5, "width_cm": 103,
	}
	store.ok("least", in, 201, "/api/v2/devices", least)
	store.send("same number", in, 422, "/api/v2/devices", least)
	store.send("not a technician", client.ActingAs(&customer), 403, "/api/v2/devices", least)

	full := with(least, object{
		"serial_number": "2026.N2", "kind": "phone", "batch": object{"number": 500, "of": 500},
		"colors": []string{"#FFAA00", "#000"}, "leased_from": "Riverside Leasing", "purchased_on": "2026-12-01", "replacement_value": 0,
	})
	store.send("every field", in, 201, "/api/v2/devices", full)
	store.send("unknown maker", in, 422, "/api/v2/devices", with(least, object{"maker_id": 99}))
	store.send("broken conditions", in, 422, "/api/v2/devices", with(full, object{
		"serial_number": "12.x", "batch": object{"number": 7, "of": 5}, "price": 10,
		"colors": []string{"red", "#fff", "#FFF"}, "leased_from": "", "purchased_on": "1980-01-01",
		"height_cm": 0, "width_cm": 2000.5, "replacement_value": "10.123",
	}))
	store.send("phone without batch", in, 422, "/api/v2/devices", with(least, object{"serial_number": "2026.N3", "kind": "phone"}))
	store.send("router with batch", in, 422, "/api/v2/devices", with(least, object{"serial_number": "2026.N3", "batch": object{"number": 1, "of": 2}}))
	store.send("bought tomorrow", in, 422, "/api/v2/devices", with(least, object{"serial_number": "2026.N3", "purchased_on": "2026-12-02"}))
	store.send("value beyond the maximum", in, 422, "/api/v2/devices", with(least, object{"serial_number": "2026.N3", "replacement_value": "1000000.01"}))
	store.send("empty body", in, 422, "/api/v2/devices", object{})
	store.send("no body", in, 422, "/api/v2/devices", nil)
	store.send("wrong types", in, 422, "/api/v2/devices", object{"maker_id": "x", "name": 5, "kind": []int{1}, "height_cm": "tall", "colors": "#fff", "batch": 3})
	store.raw("not JSON", in, 400, "/api/v2/devices", "application/json", "{")
	store.raw("a list", in, 422, "/api/v2/devices", "application/json", "[1]")
	store.raw("text", in, 422, "/api/v2/devices", "text/plain", "hello")

	target := "/api/v2/devices/" + devices[0].ID.String()
	for _, method := range []string{"PUT", "PATCH"} {
		r.on(method, "/api/v2/devices/{device}").ok("name", in, 200, target, object{"name": "Lobby router"})
	}
	update := r.on("PATCH", "/api/v2/devices/{device}")
	storeroom := client.Create(factories.Storeroom)
	update.send("every field", in, 200, target, object{"name": "Front desk router", "storeroom_id": storeroom.ID, "purchased_on": "2024-03-02", "replacement_value": 10})
	update.send("cleared", in, 200, target, object{"storeroom_id": nil, "purchased_on": nil})
	update.send("nothing", in, 200, target, object{})
	update.send("null where not allowed", in, 422, target, object{"name": nil, "replacement_value": nil})
	update.send("parts of a cent", in, 422, target, object{"replacement_value": "10.123"})
	update.send("unknown storeroom", in, 422, target, object{"storeroom_id": "01JZZZZZZZZZZZZZZZZZZZZZZZ"})
	update.send("not a ULID", in, 422, target, object{"storeroom_id": "7"})
	update.send("changed since", in.WithHeader("If-Unmodified-Since", "Mon, 30 Nov 2026 09:00:00 GMT"), 412, target, object{"name": "x"})
	update.send("not a technician", client.ActingAs(&customer), 403, target, object{"name": "x"})
	update.send("missing", in, 404, "/api/v2/devices/019b0000-0000-7000-8000-000000000000", object{"name": "x"})

	spoofed := r.on("PATCH", "/api/v2/devices/{device}")
	spoofed.record("spoofed by a form", 200, target, url.Values{"_method": {"PATCH"}, "name": {"Front desk router"}},
		in.WithoutRedirects().WithHeader("Accept", "application/json").Post(target, url.Values{"_method": {"PATCH"}, "name": {"Front desk router"}}))

	destroy := r.on("DELETE", "/api/v2/devices/{device}")
	destroy.ok("removed", in, 204, target, nil)
	client.Create(factories.Loan, func(loan *models.Loan) { loan.DeviceID, loan.Borrower = devices[1].ID, "Garden Centre" })
	client.Create(factories.Loan, func(loan *models.Loan) {
		loan.DeviceID, loan.Borrower = devices[4].ID, "Flower Shop"
		loan.StartsOn, loan.DueOn = *day(2026, time.October, 1), *day(2026, time.November, 30)
	})
	destroy.send("on loan", in, 409, "/api/v2/devices/"+devices[1].ID.String(), nil)
	destroy.send("not a technician", client.ActingAs(&customer), 403, target, nil)
	destroy.send("back from a loan", in, 204, "/api/v2/devices/"+devices[4].ID.String(), nil)
	destroy.send("missing", in, 404, target, nil)
}

func inspections(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := stock(t, client)
	in := technician(t, client)
	target := "/api/v2/devices/" + devices[0].ID.String() + "/inspections"

	store := r.on("POST", "/api/v2/devices/{device}/inspections")
	least := object{"inspector": "Sam Hill", "inspected_at": "2026-11-30 14:15", "grade": 1}
	store.ok("least", in, 201, target, least)
	store.send("every field", in, 201, target, object{
		"inspector": "Sam Hill", "inspected_at": "2026-11-30T14:15:00+01:00", "grade": 5, "next_on": "2026-12-02", "signed_at": "2026-11-30T15:00:00Z",
		"climate": object{"low": 18.5, "high": 21},
		"findings": []object{
			{"area": "case", "severity": 1},
			{
				"area": "screen", "severity": 3, "note": "Dead pixels near the corner", "position": []int{120, 4},
				"actions": []string{"photograph", "isolate"}, "repair": object{"repairer": "Lee Marsh", "hours": 3, "max_hours": 4},
			},
		},
	})
	store.send("bad grade needs findings", in, 422, target, with(least, object{"grade": 4}))
	store.send("broken findings", in, 422, target, object{
		"inspector": "temp-12", "inspected_at": "yesterday", "grade": 6, "next_on": "2026-12-01", "signed_at": "2026-11-30 15:00",
		"climate": object{"low": 21, "high": 20},
		"findings": []object{
			{"area": "back", "severity": 4},
			{"area": "screen", "severity": 3, "note": "short", "position": []int{-1}, "actions": []string{"clean", "clean", "discard"}},
			{"area": "power", "severity": 1, "repair": object{"hours": 5, "max_hours": 5}},
		},
	})
	store.send("empty body", in, 422, target, object{})
	store.send("wrong types", in, 422, target, object{"inspector": 1, "findings": object{"area": "case"}, "climate": []int{1}, "grade": 1.5})
	store.send("too large", in, 413, target, with(least, object{"inspector": strings.Repeat("x", 5000)}))
	store.send("missing device", in, 404, "/api/v2/devices/019b0000-0000-7000-8000-000000000000/inspections", least)
}

func photographs(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := stock(t, client)
	in := technician(t, client)
	target := "/api/v2/devices/" + devices[0].ID.String() + "/photo"

	store := r.on("POST", "/api/v2/devices/{device}/photo")
	store.upload("no token", client.NewBrowser(), 401, target, nil, webtest.FakeImage("photo", "front.png", 20, 10))
	store.upload("wrong scope", in.WithScopes("other"), 403, target, nil, webtest.FakeImage("photo", "front.png", 20, 10))
	store.upload("least", in, 201, target, nil, webtest.FakeImage("photo", "front.png", 20, 10))
	store.upload("replaces is needed", in, 422, target, nil, webtest.FakeImage("photo", "front.png", 20, 10))
	store.upload("every field", in, 201, target, url.Values{"caption": {"Front"}, "replaces": {"true"}},
		webtest.FakeImage("photo", "front.png", 40, 20),
		webtest.FakeImage("details[]", "corner.png", 4, 4),
		webtest.FakeImage("details[]", "back.png", 4, 4),
		webtest.File{Field: "notes", Name: "notes.txt", Content: []byte("Taken at the desk")})
	store.upload("wrong kinds", in, 422, target, nil,
		webtest.File{Field: "photo", Name: "front.png", Content: []byte("not an image")},
		webtest.File{Field: "details[]", Name: "corner.gif", Content: []byte("GIF89a")},
		webtest.File{Field: "notes", Name: "notes.exe", Content: []byte("MZ")})
	store.upload("no photo", in, 422, target, url.Values{"caption": {strings.Repeat("x", 141)}})
	store.upload("too many files", in, 413, target, nil,
		webtest.FakeImage("photo", "1.png", 2, 2), webtest.FakeImage("details[]", "2.png", 2, 2), webtest.FakeImage("details[]", "3.png", 2, 2),
		webtest.FakeImage("details[]", "4.png", 2, 2), webtest.FakeImage("details[]", "5.png", 2, 2))
	store.upload("customer", asBuyer(client), 403, target, nil, webtest.FakeImage("photo", "front.png", 20, 10))
	store.upload("too large", in, 413, target, nil, webtest.FakeFile("photo", "front.png", 300))
	store.send("as JSON", in, 422, target, object{"photo": "front.png"})

	dated(t, r, client, "local", *client.Find[models.Device](devices[0].ID).PhotoPath)
	show := r.on("GET", "/api/v2/devices/{device}/photo")
	show.ok("whole", in, 200, target, nil)
	show.send("first bytes", in.WithHeader("Range", "bytes=0-7"), 206, target, nil)
	show.send("past the end", in.WithHeader("Range", "bytes=999999-"), 416, target, nil)
	show.send("never photographed", in, 404, "/api/v2/devices/"+devices[1].ID.String()+"/photo", nil)
	original := r.on("GET", "/api/v2/devices/{device}/photo/original")
	original.ok("download", in, 200, target+"/original", nil)
	original.send("never photographed", in, 404, "/api/v2/devices/"+devices[1].ID.String()+"/photo/original", nil)

	must(t, os.Chtimes("../../resources/floors/1.svg", opening, opening))
	plan := r.on("GET", "/api/v2/floors/{floor}")
	plan.ok("inline", client.WithHeader("Accept", "image/svg+xml"), 200, "/api/v2/floors/1", nil)
	plan.send("no such floor", client, 404, "/api/v2/floors/9", nil)
	plan.send("not a number", client, 404, "/api/v2/floors/attic", nil)
}

func storeroomsAndTopics(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := stock(t, client)
	in := technician(t, client)
	storeroom := client.Create(factories.Storeroom, func(storeroom *models.Storeroom) { storeroom.Name = "Ground floor" })
	bare := client.Create(factories.Storeroom, func(storeroom *models.Storeroom) {
		storeroom.Name, storeroom.Floor, storeroom.SensorAddress, storeroom.Calibration = "Cellar", -1, nil, nil
		storeroom.Settings = db.JSON[map[string]any]{}
	})

	r.on("GET", "/api/v2/storerooms").ok("by floor", in, 200, "/api/v2/storerooms", nil)
	show := r.on("GET", "/api/v2/storerooms/{storeroom}")
	show.ok("found", in, 200, "/api/v2/storerooms/"+storeroom.ID, nil)
	show.send("nothing optional", in, 200, "/api/v2/storerooms/"+bare.ID, nil)
	show.send("missing", in, 404, "/api/v2/storerooms/01JZZZZZZZZZZZZZZZZZZZZZZZ", nil)
	show.send("not a ULID", in, 404, "/api/v2/storerooms/1", nil)

	sensor := r.on("PUT", "/api/v2/storerooms/{storeroom}/sensor")
	least := object{"address": "10.0.4.18", "gateway": "10.0.4.1", "mac": "00:1B:44:11:3A:B7", "calibration": "AP8Q"}
	sensor.ok("least", in, 200, "/api/v2/storerooms/"+bare.ID+"/sensor", least)
	sensor.send("every field", in, 200, "/api/v2/storerooms/"+storeroom.ID+"/sensor", with(least, object{
		"address": "2001:db8::1", "fallback": "2001:db8::2", "firmware": "019b0000-0000-7000-8000-000000000000", "extra": `{"battery":80}`,
	}))
	sensor.send("nothing right", in, 422, "/api/v2/storerooms/"+storeroom.ID+"/sensor", object{
		"address": "300.1.1.1", "gateway": "2001:db8::1", "fallback": "10.0.0.1", "mac": "zz", "calibration": "***",
		"firmware": "2b1f0a52-6c39-4c2f-9c0a-0b8f1f6c2f11", "extra": "{",
	})
	sensor.send("same address", in, 422, "/api/v2/storerooms/"+storeroom.ID+"/sensor", with(least, object{"gateway": "10.0.4.18"}))
	sensor.send("missing storeroom", in, 404, "/api/v2/storerooms/01JZZZZZZZZZZZZZZZZZZZZZZZ/sensor", least)

	settings := r.on("PATCH", "/api/v2/storerooms/{storeroom}/settings")
	target := "/api/v2/storerooms/" + storeroom.ID + "/settings"
	settings.ok("least", in, 200, target, object{"lux": 50})
	settings.send("every field", in, 200, target, object{
		"lux": 300, "staffed_only": true, "label": "Dim", "fan_speed": 0.5, "settings": object{"alarm": []int{1, 2}, "shutters": nil},
	})
	settings.send("nothing right", in, 422, target, object{
		"lux": 9.5, "staffed_only": "maybe", "label": 5, "fan_speed": "fast", "settings": object{"heater": 1},
	})
	settings.send("a number as text", in, 422, target, object{"lux": "50"})
	settings.send("empty body", in, 422, target, object{})

	topic := client.Create(factories.Topic, func(topic *models.Topic) { topic.Name = "Networking" })
	client.Create(factories.Topic, func(topic *models.Topic) { topic.Name = "Billing" })
	must(t, model.AttachTo(client.Context(), &devices[0], "topics", topic.ID))
	course := client.Create(factories.Course, func(e *models.Course) { e.Slug, e.Title = "first-router", "Your First Router" })
	must(t, model.AttachTo(client.Context(), &course, "topics", topic.ID))
	shown := r.on("GET", "/api/v2/topics/{topic}")
	shown.ok("of both kinds", in, 200, "/api/v2/topics/1", nil)
	shown.send("of nothing", in, 200, "/api/v2/topics/2", nil)
	shown.send("missing", in, 404, "/api/v2/topics/9", nil)
	shown.send("not a number", in, 404, "/api/v2/topics/networking", nil)
}
