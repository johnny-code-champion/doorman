package wire

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type rt func(*http.Request) (*http.Response, error)

func (f rt) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

const good = `{"occupancy":true,"people":1,"last_activity":"now","noise_level":10,"updated":"2026-12-14T00:00:00Z","history":[]}`

func TestFetch(t *testing.T) {
	var req *http.Request
	var body []byte
	c := Client{Version: "test", Base: "https://api.example/", Transport: rt(func(r *http.Request) (*http.Response, error) {
		req = r
		if r.Body != nil {
			body, _ = io.ReadAll(r.Body)
		}
		return reply(200, good), nil
	})}
	r, err := c.Fetch(60)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Occupancy {
		t.Fatal("reading not parsed")
	}
	if req.URL.Path != "/api/v1/presence" || req.URL.Query().Get("history_minutes") != "60" {
		t.Fatalf("url = %s", req.URL)
	}
	if req.Header.Get("User-Agent") != "doorman/test" {
		t.Fatalf("ua = %q", req.Header.Get("User-Agent"))
	}
	if got := req.Header.Get("Content-Type"); got != "" {
		t.Fatalf("content-type = %q, want empty", got)
	}
	if len(body) != 0 {
		t.Fatalf("body = %q, want empty", body)
	}
	if req.Header.Get("X-Doorman-Sig") == "" || req.Header.Get("X-Doorman-Ts") == "" {
		t.Fatal("missing signature headers")
	}
}

func TestFetchBadResponses(t *testing.T) {
	for _, body := range []string{"null", "[]", ""} {
		c := Client{Version: "test", Base: "https://api.example", Transport: rt(func(*http.Request) (*http.Response, error) {
			return reply(200, body), nil
		})}
		if _, err := c.Fetch(60); err == nil {
			t.Fatalf("accepted %q", body)
		}
	}
	c := Client{Version: "test", Base: "https://api.example", Transport: rt(func(*http.Request) (*http.Response, error) {
		return reply(200, strings.Repeat("x", 1<<20+1)), nil
	})}
	if _, err := c.Fetch(60); err == nil {
		t.Fatal("accepted oversized response")
	}
}

func TestFetchRetries(t *testing.T) {
	calls := 0
	c := Client{Version: "test", Base: "https://api.example", Transport: rt(func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return reply(500, ""), nil
		}
		return reply(200, good), nil
	})}
	start := time.Now()
	if _, err := c.Fetch(60); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
	if time.Since(start) < 2*time.Second {
		t.Fatal("retry slept too little")
	}
}

func TestFetchTransportError(t *testing.T) {
	c := Client{Version: "test", Base: "https://api.example", Transport: rt(func(*http.Request) (*http.Response, error) {
		return nil, io.ErrUnexpectedEOF
	})}
	if _, err := c.Fetch(60); err == nil {
		t.Fatal("accepted transport error")
	}
}
