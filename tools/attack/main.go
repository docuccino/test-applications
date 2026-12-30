// Command attack sends requests to a copy of an application on this computer,
// and does not wait for an answer before the next. Each caller has a name, whose
// cookies it keeps for the next call, or a token, or is "guest".
//
//	go run ./attack 'kim: POST /auth/session {"email":"customer@example.com","password":"password"}'
//	go run ./attack -n 10 'kim: POST /auth/two-factor-challenge {"code":"{{code SECRET}}"}'
//	go run ./attack -after 200ms 'owner: PUT /one {"x":1}' 'thief: POST /other {"y":2}'
//	go run ./attack -late 500ms 'kim: PUT /first {"x":1}' 'lee: PUT /last {"y":2}'
package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	written = regexp.MustCompile(`(?s)^([\w|-]+): ([A-Z]+) (/\S*) ?(.*)$`)
	code    = regexp.MustCompile(`\{\{code ([A-Z2-7]+)\}\}`)
	client  = &http.Client{
		Transport:     &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Timeout:       time.Minute,
	}
)

// A caller is a browser with its cookies, or whoever has a token.
type caller struct {
	sync.Mutex
	token   string
	cookies map[string]string
}

// late is a body that arrives after the headers.
type late struct {
	io.Reader
	wait time.Duration
}

func (l *late) Read(into []byte) (int, error) {
	time.Sleep(l.wait)
	l.wait = 0

	return l.Reader.Read(into)
}

func (c *caller) send(base, method, path, body string, wait time.Duration) string {
	body = code.ReplaceAllStringFunc(body, func(m string) string { return codeOf(code.FindStringSubmatch(m)[1], time.Now()) })
	request, err := http.NewRequest(method, base+path, strings.NewReader(body))
	if err != nil {
		return err.Error()
	}
	if wait > 0 {
		request.Body = io.NopCloser(&late{request.Body, wait})
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Referer", base+"/")
	request.Header.Set("Content-Type", "application/json")
	c.Lock()
	for name, value := range c.cookies {
		request.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	if csrf, _ := url.QueryUnescape(c.cookies["XSRF-TOKEN"]); csrf != "" {
		request.Header.Set("X-XSRF-TOKEN", csrf)
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	c.Unlock()

	response, err := client.Do(request)
	if err != nil {
		return err.Error()
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(io.LimitReader(response.Body, 2000))
	c.Lock()
	defer c.Unlock()
	for _, cookie := range response.Cookies() {
		c.cookies[cookie.Name] = cookie.Value
	}
	said := fmt.Sprintf("%d %s", response.StatusCode, content)
	for _, name := range []string{"Location", "Retry-After"} {
		if value := response.Header.Get(name); value != "" {
			said += " [" + name + ": " + value + "]"
		}
	}

	return said
}

// codeOf is what an authenticator application shows for a secret (RFC 6238).
func codeOf(secret string, at time.Time) string {
	key, _ := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	mac := hmac.New(sha1.New, key)
	_ = binary.Write(mac, binary.BigEndian, at.Unix()/30)
	sum := mac.Sum(nil)

	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(sum[sum[19]&15:])&0x7fffffff%1_000_000)
}

func run(base, folder string, times int, after, wait time.Duration, requests []string, out io.Writer) error {
	callers := map[string]*caller{}
	for _, request := range requests {
		parts := written.FindStringSubmatch(request)
		if parts == nil {
			return fmt.Errorf("write %q as 'who: METHOD /path {json}', where who is a name, guest or a token", request)
		}
		who := &caller{cookies: map[string]string{}}
		if len(parts[1]) > 30 {
			who.token = parts[1]
		} else {
			if content, err := os.ReadFile(filepath.Join(folder, parts[1]+".cookies")); err == nil && parts[1] != "guest" {
				_ = json.Unmarshal(content, &who.cookies)
			}
			who.send(base, "GET", "/csrf-cookie", "", 0)
		}
		if callers[parts[1]] == nil {
			callers[parts[1]] = who
		}
	}

	var all sync.WaitGroup
	for i, request := range requests {
		parts := written.FindStringSubmatch(request)
		if i > 0 {
			time.Sleep(after)
		}
		late := time.Duration(0)
		if i == len(requests)-1 {
			late = wait
		}
		for range times {
			all.Go(func() {
				said := callers[parts[1]].send(base, parts[2], parts[3], parts[4], late)
				fmt.Fprintf(out, "%.12s %s %s: %s\n", parts[1], parts[2], parts[3], said)
			})
		}
	}
	all.Wait()
	for name, who := range callers {
		if content, _ := json.Marshal(who.cookies); who.token == "" {
			if err := os.WriteFile(filepath.Join(folder, name+".cookies"), content, 0o600); err != nil {
				return err
			}
		}
	}

	return nil
}

func main() {
	port := flag.Int("port", 8123, "the port of the copy, on 127.0.0.1")
	folder := flag.String("in", os.TempDir(), "the folder that keeps the cookies")
	times := flag.Int("n", 1, "how many times each request is sent, at once")
	after := flag.Duration("after", 0, "how long each request waits after the one before it")
	wait := flag.Duration("late", 0, "how long after its headers the body of the last request arrives")
	flag.Parse()
	if err := run(fmt.Sprintf("http://127.0.0.1:%d", *port), *folder, *times, *after, *wait, flag.Args(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
