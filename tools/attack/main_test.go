package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// lines is where answers that come at once are written, one after the other.
type lines struct {
	sync.Mutex
	strings.Builder
}

func (l *lines) Write(line []byte) (int, error) {
	l.Lock()
	defer l.Unlock()

	return l.Builder.Write(line)
}

func TestAttack(t *testing.T) {
	var mu sync.Mutex
	arrived, waited := map[string]time.Time{}, map[string]time.Duration{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/csrf-cookie" {
			http.SetCookie(w, &http.Cookie{Name: "XSRF-TOKEN", Value: "a%3Db"})
			return
		}
		began := time.Now()
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		arrived[r.URL.Path] = began
		waited[r.URL.Path] = time.Since(began)
		mu.Unlock()
		w.Header().Set("Location", "/next")
		w.WriteHeader(http.StatusFound)
		_, _ = io.WriteString(w, r.Header.Get("X-XSRF-TOKEN")+r.Header.Get("Authorization")+string(body))
	}))
	defer server.Close()

	folder, token := t.TempDir(), strings.Repeat("t", 40)
	for _, test := range []struct {
		requests []string
		times    int
		want     []string
	}{
		{[]string{`kim: POST /in {"a":1}`}, 3, []string{`kim POST /in: 302 a=b{"a":1} [Location: /next]`}},
		{[]string{`kim: DELETE /in`}, 1, []string{`kim DELETE /in: 302 a=b [Location: /next]`}},
		{[]string{token + `: GET /in`}, 1, []string{`302 Bearer ` + token}},
		{[]string{`kim: PUT /late {"b":2}`, `guest: PUT /late {"c":3}`}, 1, []string{`kim PUT /late: 302 a=b{"b":2}`, `guest PUT /late: 302 a=b{"c":3}`}},
	} {
		var out lines
		if err := run(server.URL, folder, test.times, 0, 0, test.requests, &out); err != nil {
			t.Fatal(err)
		}
		for _, want := range test.want {
			if got := strings.Count(out.String(), want); got != test.times {
				t.Errorf("%q has %q %d times, want %d", out.String(), want, got, test.times)
			}
		}
	}

	if err := run(server.URL, folder, 1, 100*time.Millisecond, 0, []string{`kim: PUT /first {}`, `lee: PUT /last {}`}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if got := arrived["/last"].Sub(arrived["/first"]); got < 50*time.Millisecond {
		t.Errorf("the last came %v after the first", got)
	}
	if err := run(server.URL, folder, 1, 0, 200*time.Millisecond, []string{`kim: PUT /first {}`, `lee: PUT /last {}`}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if waited["/first"] > 100*time.Millisecond || waited["/last"] < 100*time.Millisecond {
		t.Errorf("the bodies came this long after the headers: %v", waited)
	}
	for _, wrong := range []string{"GET /in", "../kim: GET /in", "a/b: GET /in"} {
		if err := run(server.URL, folder, 1, 0, 0, []string{wrong}, io.Discard); err == nil {
			t.Errorf("%q was sent", wrong)
		}
	}
	// From the tests in RFC 6238.
	if got := codeOf("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", time.Unix(1111111109, 0)); got != "081804" {
		t.Errorf("the code is %s", got)
	}
}
