// Package signature signs what one application sends another, and checks it.
package signature

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// tolerance is how old a signature may be, so nobody can send a request again later.
const tolerance = 5 * time.Minute

// Sign makes the value of a signature header: "t=<unix time>,v1=<HMAC-SHA256>".
func Sign(secret string, at time.Time, body []byte) string {
	stamp := strconv.FormatInt(at.Unix(), 10)

	return fmt.Sprintf("t=%s,v1=%s", stamp, hex.EncodeToString(sum(secret, stamp, body)))
}

// Valid tells whether the header was made with the secret, for this body and lately.
func Valid(secret, header string, now time.Time, body []byte) bool {
	stamp, given, found := strings.Cut(strings.TrimPrefix(header, "t="), ",v1=")
	sent, err := strconv.ParseInt(stamp, 10, 64)
	if !found || err != nil || secret == "" {
		return false
	}
	if age := now.Sub(time.Unix(sent, 0)).Abs(); age > tolerance {
		return false
	}
	mac, err := hex.DecodeString(given)

	return err == nil && hmac.Equal(mac, sum(secret, stamp, body))
}

func sum(secret, stamp string, body []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stamp + "."))
	mac.Write(body)

	return mac.Sum(nil)
}
