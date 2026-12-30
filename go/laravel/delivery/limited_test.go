package delivery

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestALongAnswerIsCutOff(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for range 100 {
			if _, err := w.Write(make([]byte, maxAnswer)); err != nil {
				return
			}
		}
	}))
	defer server.Close()

	res, err := (&http.Client{Transport: limited{http.DefaultTransport}}).Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != maxAnswer {
		t.Errorf("%d bytes were read, not %d", len(body), maxAnswer)
	}
}
