package main

import (
	"strings"
	"testing"
)

// A framework that adds a header to every answer needs one line, which must not
// hide another value of that header.
func TestADifferenceOnEveryRoute(t *testing.T) {
	everywhere := object{"route": "*", "case": "*", "what": `cache-control: only this application sends "private".`, "reason": "A test."}
	send := func(value string) func(string, object, object) {
		return func(_ string, list, second object) {
			list["applications"].(object)["php/other"].(object)["differs"] = []object{everywhere}
			for _, i := range []int{1, 2} {
				second["evidence"].([]object)[i]["Headers"] = object{"cache-control": value}
			}
		}
	}

	if problems := two(t, send("private")); len(problems) > 0 {
		t.Errorf("one line should do for every route: %v", problems)
	}
	if problems := two(t, send("public")); !strings.Contains(strings.Join(problems, "\n"), `only this application sends "public"`) {
		t.Errorf("another value should not be hidden: %v", problems)
	}

	everywhere["what"] = "cache-control"
	if problems := two(t, send("private")); len(problems) == 0 {
		t.Error("a line for every route should need the whole sentence")
	}
}

func TestTheOrderOfAQueryMeansNothing(t *testing.T) {
	a := "http://example.com/api/tickets?filter%5Bstatus%5D=open&include=tags&page=1"
	if masked(a) != masked("http://example.com/api/tickets?page=1&include=tags&filter%5Bstatus%5D=open") {
		t.Error("the same parameters in another order should be the same address")
	}
	if masked(a) == masked("http://example.com/api/tickets?filter%5Bstatus%5D=open&include=tags&page=2") {
		t.Error("another page should be another address")
	}
}
