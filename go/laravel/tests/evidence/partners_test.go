package evidence_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func partners(t *testing.T, r *recorder) {
	client := helpdesk(t, r)
	_, devices := stock(t, client)
	devices[0].Partner, devices[1].Partner = new("riverside"), new("hillside")
	must(t, model.Save(client.Context(), &devices[0]))
	must(t, model.Save(client.Context(), &devices[1]))
	of := func(partner string) func(*models.Credit) {
		return func(credit *models.Credit) { credit.Partner = &partner }
	}
	client.Create(factories.Credit, sam, of("riverside"))
	client.Create(factories.Credit, sam, of("riverside"), empty)
	client.Create(factories.Credit, sam, of("hillside"))

	host := "http://riverside.partners.example.com"
	in := client.WithHeader("X-Partner-Key", "riverside-key")

	hello := r.on("GET", "/api/partners/hello")
	hello.ok("text is left alone", in, 200, host+"/api/partners/hello", nil)
	hello.send("no key", client, 401, host+"/api/partners/hello", nil)
	hello.send("the key of another partner", client.WithHeader("X-Partner-Key", "hillside-key"), 401, host+"/api/partners/hello", nil)
	hello.send("a partner we do not know", in, 401, "http://nobody.partners.example.com/api/partners/hello", nil)

	device := r.on("GET", "/api/partners/devices/{device}")
	device.ok("enveloped", in, 200, host+"/api/partners/devices/"+devices[0].ID.String(), nil)
	device.send("of another partner", in, 404, host+"/api/partners/devices/"+devices[1].ID.String(), nil)
	device.send("missing", in, 404, host+"/api/partners/devices/019b0000-0000-7000-8000-000000000000", nil)
	device.send("on the main domain", in, 404, "/api/partners/devices/"+devices[0].ID.String(), nil)

	credit := r.on("GET", "/api/partners/credits/{credit}")
	credit.ok("found", in, 200, host+"/api/partners/credits/1", nil)
	credit.send("of another partner", in, 404, host+"/api/partners/credits/3", nil)
	credit.send("missing", in, 404, host+"/api/partners/credits/9", nil)

	closing := r.on("DELETE", "/api/partners/credits/{credit}")
	closing.ok("closed", in, 200, host+"/api/partners/credits/2", nil)
	closing.send("money left", in, 409, host+"/api/partners/credits/1", nil)
	closing.send("of another partner", in, 404, host+"/api/partners/credits/3", nil)

	rate := r.on("GET", "/api/partners/rates/{currency}")
	rate.ok("known", in, 200, host+"/api/partners/rates/eur", nil)
	rate.send("unknown", in, 422, host+"/api/partners/rates/gbp", nil)
	rate.send("without rates", in, 500, host+"/api/partners/rates/xts", nil)
}
