package feature_test

import (
	"regexp"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// The query builder offers a count and an "exists" for each relation, also when
// the model has no field to hold it. Then the include that it offers is a 500.
func TestEveryIncludeThatIsOfferedWorks(t *testing.T) {
	client := tests.New(t)
	boss := client.Create(factories.User, func(user *models.User) { user.Admin, user.Role = true, models.RoleTechnician })
	in := client.ActingAs(&boss)
	client.Create(factories.Device)
	client.Create(factories.Ticket.For(client.Create(factories.Customer)))

	// Our own answer has a list, that of the package a sentence.
	offered := regexp.MustCompile(`"allowed":\[(.+)\]|includes \[nothing\] not allowed, allowed: \[(.+)\]`)
	name := regexp.MustCompile(`[\w.]+`)
	for _, path := range []string{"/api/customers", "/api/tickets", "/api/admin/users", "/api/framework/makers/1"} {
		allowed := offered.FindStringSubmatch(in.GetJSON(path + "?include=nothing").Body)
		if allowed == nil {
			t.Errorf("%s does not say which includes it has", path)

			continue
		}
		for _, include := range name.FindAllString(allowed[1]+allowed[2], -1) {
			if res := in.GetJSON(path + "?include=" + include); res.Status != 200 {
				t.Errorf("%s?include=%s: %d (%v)", path, include, res.Status, res.Cause)
			}
		}
	}
}
