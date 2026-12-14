// Package wire builds and sends the reading request.
package wire

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/johnny-code-champion/doorman-signing/signing"
	"github.com/johnny-code-champion/doorman/internal/reading"
)

// Client talks to the office feed.
type Client struct {
	Version   string
	Base      string
	Transport http.RoundTripper
}

// Fetch sends one reading request.
func (c Client) Fetch(historyMinutes int) (reading.Reading, error) {
	var zero reading.Reading

	url := fmt.Sprintf("%s/api/v1/presence?history_minutes=%d", strings.TrimRight(c.Base, "/"), historyMinutes)
	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: c.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return fmt.Errorf("feed: unexpected redirect")
		},
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequest(http.MethodPost, url, nil)
		if err != nil {
			return zero, err
		}
		req.Header.Set("User-Agent", "doorman/"+c.Version)
		if err := sign(req); err != nil {
			return zero, err
		}

		resp, err := client.Do(req)
		if err != nil {
			return zero, err
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
		resp.Body.Close()
		if err != nil {
			return zero, err
		}
		if len(data) > 1<<20 {
			return zero, fmt.Errorf("feed: response too large")
		}
		if resp.StatusCode == http.StatusOK {
			trim := bytes.TrimSpace(data)
			if len(trim) == 0 || trim[0] != '{' {
				return zero, fmt.Errorf("feed: bad response")
			}
			r, err := reading.Parse(trim)
			if err != nil {
				return zero, fmt.Errorf("feed: bad response")
			}
			if err := signing.Verify(resp); err != nil {
				return zero, fmt.Errorf("feed: bad response")
			}
			return r, nil
		}
		lastErr = fmt.Errorf("feed: status %d", resp.StatusCode)
		if resp.StatusCode >= 500 && resp.StatusCode <= 599 && attempt == 0 {
			time.Sleep(2 * time.Second)
			continue
		}
		return zero, lastErr
	}
	return zero, lastErr
}

func sign(req *http.Request) error {
	seed, err := hex.DecodeString(signing.SigningSeed())
	if err != nil || len(seed) != ed25519.SeedSize {
		return fmt.Errorf("doorman: invalid signing seed")
	}
	key := ed25519.NewKeyFromSeed(seed)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	msg := []byte(req.Method + "\n" + req.URL.RequestURI() + "\n" + ts)
	req.Header.Set("X-Doorman-Ts", ts)
	req.Header.Set("X-Doorman-Sig", hex.EncodeToString(ed25519.Sign(key, msg)))
	return nil
}
