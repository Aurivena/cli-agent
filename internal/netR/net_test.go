package netR

import (
	"cli-agent/internal/models"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

type trackedBody struct {
	*strings.Reader
	closed bool
}

func (body *trackedBody) Close() error { body.closed = true; return nil }

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestResponseOwnership(t *testing.T) {
	for _, status := range []int{200, 429, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			body := &trackedBody{Reader: strings.NewReader("message")}
			client := &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
				if req.Header.Get("Authorization") != "" {
					t.Error("unexpected authorization")
				}
				return &http.Response{StatusCode: status, Body: body, Header: http.Header{"Retry-After": {"2"}}}, nil
			})}
			result, err := RequestNewContext(t.Context(), client, nil, "", "http://localhost")
			if status == 200 {
				if err != nil || body.closed || result == nil {
					t.Fatalf("caller must receive an open body: %v", err)
				}
				result.Close()
				return
			}
			if err == nil || !body.closed {
				t.Fatal("expected error and closed body")
			}
			if status == 429 {
				var limit *models.RateLimitError
				if !errors.As(err, &limit) || !limit.HasRetryAfter || limit.RetryAfter != 2*time.Second {
					t.Fatalf("invalid delay: %v", err)
				}
			}
		})
	}
}
func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		header string
		delay  time.Duration
		ok     bool
	}{
		{"0", 0, true}, {"-1", 0, false}, {"", 0, false}, {"99999999999999999", 0, false},
		{now.Add(time.Minute).Format(http.TimeFormat), time.Minute, true},
		{now.Add(-time.Minute).Format(http.TimeFormat), 0, true},
	} {
		if d, ok := retryAfter(tc.header, now); d != tc.delay || ok != tc.ok {
			t.Errorf("%q: %v,%v", tc.header, d, ok)
		}
	}
}
