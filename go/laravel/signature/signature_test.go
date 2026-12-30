package signature

import (
	"testing"
	"time"
)

func TestValid(t *testing.T) {
	now := time.Date(2026, time.December, 1, 9, 30, 0, 0, time.UTC)
	body := []byte(`{"id":"evt_1"}`)
	good := Sign("secret", now, body)

	for name, test := range map[string]struct {
		secret, header string
		at             time.Time
		body           []byte
		want           bool
	}{
		"right":             {"secret", good, now, body, true},
		"a little late":     {"secret", good, now.Add(4 * time.Minute), body, true},
		"too late":          {"secret", good, now.Add(6 * time.Minute), body, false},
		"from the future":   {"secret", good, now.Add(-6 * time.Minute), body, false},
		"another body":      {"secret", good, now, []byte("{}"), false},
		"another secret":    {"other", good, now, body, false},
		"no secret set":     {"", Sign("", now, body), now, body, false},
		"no header":         {"secret", "", now, body, false},
		"not a signature":   {"secret", "t=x,v1=zz", now, body, false},
		"without its time":  {"secret", good[len("t=1796117400,"):], now, body, false},
		"with another time": {"secret", "t=1796117401" + good[len("t=1796117400"):], now, body, false},
	} {
		if got := Valid(test.secret, test.header, test.at, test.body); got != test.want {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}
