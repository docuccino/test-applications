package delivery

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"go.laravel.com/validation"
)

var errPrivate = errors.New("delivery: the address is not on the public internet")

// reserved are ranges that netip has no method for. Some of them reach a
// private address by another name, such as 64:ff9b::10.0.0.1.
var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("::/96"),
}

// public tells whether anybody on the internet could reach the address.
func public(address netip.Addr) bool {
	address = address.Unmap()
	if !address.IsGlobalUnicast() || address.IsPrivate() {
		return false
	}
	for _, prefix := range reserved {
		if prefix.Contains(address) {
			return false
		}
	}

	return true
}

// PublicURL is a rule that refuses links to this machine and to private
// networks. A name can point somewhere else later, so [transport] looks at the
// address again when it connects.
func PublicURL(_ context.Context, field validation.Field) error {
	link, err := url.Parse(field.String())
	if err != nil || field.Empty() {
		return nil
	}

	host := strings.ToLower(strings.TrimSuffix(link.Hostname(), "."))
	address, err := netip.ParseAddr(host)
	if err == nil && !public(address) || err != nil && !strings.Contains(host, ".") ||
		strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".local") {
		return field.Fail("The :attribute must be an address on the public internet.")
	}

	return nil
}

// transport connects to public addresses only. It checks the address the name
// led to, just before connecting, and it uses no proxy that could look it up again.
var transport = &http.Transport{
	DialContext: (&net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			target, err := netip.ParseAddrPort(address)
			if err != nil {
				return err
			}
			if !public(target.Addr()) {
				return errPrivate
			}

			return nil
		},
	}).DialContext,
	TLSHandshakeTimeout:   5 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
	MaxIdleConns:          20,
	IdleConnTimeout:       30 * time.Second,
}
