package delivery

import (
	"io"
	"net/http"
)

// maxAnswer is how much of an answer we read. Only its status matters to us.
const maxAnswer = 64 << 10

// limited cuts off the answers of a transport, because the other application
// could send without end.
type limited struct{ http.RoundTripper }

func (l limited) RoundTrip(req *http.Request) (*http.Response, error) {
	res, err := l.RoundTripper.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	res.Body = struct {
		io.Reader
		io.Closer
	}{io.LimitReader(res.Body, maxAnswer), res.Body}

	return res, nil
}
