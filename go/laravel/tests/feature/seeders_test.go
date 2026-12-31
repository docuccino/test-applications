package feature_test

import (
	"testing"

	"app/database/seeders"
	"app/tests"
)

// The demo that `make run` starts with has to work, and its people have to get in.
func TestTheDemo(t *testing.T) {
	client := tests.New(t)
	if seeded := client.Command("db:seed"); seeded.Err != nil {
		t.Fatal(seeded.Err)
	}
	for _, person := range seeders.People {
		client.NewBrowser().PostJSON("/auth/session", map[string]any{"email": person.Email, "password": "password"}).AssertOK()
	}
	client.WithHeader("X-Screen-Key", "desk-7").Get("/api/framework/screens/greeting").AssertOK().AssertSee("Service desk")
	client.GetJSON("/api/articles/restart-your-router").AssertOK()
	client.GetJSON("/api/v2/courses/first-router").AssertOK()
}
