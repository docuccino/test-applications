package delivery

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"go.laravel.com/validation"
)

func TestPublic(t *testing.T) {
	for address, want := range map[string]bool{
		"203.0.113.10": true, "2001:db8::1": true,
		"127.0.0.1": false, "10.0.0.1": false, "172.16.0.1": false, "192.168.1.1": false, "169.254.169.254": false,
		"100.64.0.1": false, "0.0.0.0": false, "224.0.0.1": false, "255.255.255.255": false, "198.18.0.1": false,
		"::1": false, "::": false, "fe80::1": false, "fd00::1": false, "::ffff:127.0.0.1": false, "64:ff9b::a00:1": false, "2002:a00:1::": false,
	} {
		if got := public(netip.MustParseAddr(address)); got != want {
			t.Errorf("public(%s) = %v, want %v", address, got, want)
		}
	}
}

func TestPublicURL(t *testing.T) {
	for link, allowed := range map[string]bool{
		"https://hooks.example.com/a": true, "https://203.0.113.10/": true,
		"https://localhost/": false, "https://LOCALHOST./": false, "https://db/": false, "https://db.internal/": false,
		"https://printer.local/": false, "https://127.0.0.1/": false, "https://[::1]/": false, "https://a.localhost/": false,
	} {
		err := PublicURL(t.Context(), validation.Field{Path: "url", Present: true, Value: link})
		if (err == nil) != allowed {
			t.Errorf("PublicURL(%s) = %v, want allowed: %v", link, err, allowed)
		}
	}
}

// A name may lead to a private address, so the check has to be made when connecting.
func TestTheTransportRefusesPrivateAddresses(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the request reached this machine")
	}))
	defer server.Close()

	res, err := (&http.Client{Transport: transport}).Get(strings.Replace(server.URL, "127.0.0.1", "localhost", 1))
	if err == nil {
		res.Body.Close()
		t.Fatal("the request was sent")
	}
	if !strings.Contains(err.Error(), errPrivate.Error()) {
		t.Errorf("got %v, want %v", err, errPrivate)
	}
}
