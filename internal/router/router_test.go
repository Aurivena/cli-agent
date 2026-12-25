package router

import (
	"cli-agent/internal/bootstrap"
	"cli-agent/internal/brain"
	"cli-agent/internal/models"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestStreamHistory(t *testing.T) {
	const fragment = `data:{"choices":[{"delta":{"content":"hi"}}]}` + "\n\n"
	for _, tc := range []struct {
		name, tail string
		success    bool
	}{
		{"complete", "data: [DONE]\n", true},
		{"eof", "", false},
		{"invalid", "data: {\ndata: [DONE]\n", false},
		{"provider", `data: {"error":{"message":"failed"}}` + "\ndata: [DONE]\n", false},
		{"event", "event: error\ndata: [DONE]\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, fragment, tc.tail)
			}))
			defer server.Close()
			history := brain.NewHistory(4)
			router := NewRouter(history, brain.NewMemory(nil), bootstrap.AI{URL: server.URL, Stream: true}, "")
			answer, err := router.Ask(t.Context(), "question", "")
			if tc.success {
				if err != nil || answer != "hi" || len(history.Get()) != 2 {
					t.Fatalf("answer=%q err=%v history=%v", answer, err, history.Get())
				}
			} else if err == nil || len(history.Get()) != 0 {
				t.Fatalf("expected failure with empty history: %v", err)
			}
		})
	}
}
func TestCancelRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() {
			time.Sleep(time.Second)
			cancel()
		}()
		calls := 0
		_, err := attempts(ctx, nil, func(context.Context, []byte) (string, error) {
			calls++
			return "", models.ErrToManyRequest
		})
		if !errors.Is(err, context.Canceled) || calls != 1 {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
	})
}
func TestLastRetryError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		calls := 0
		var last error
		_, err := attempts(t.Context(), nil, func(context.Context, []byte) (string, error) {
			calls++
			last = &models.RateLimitError{HasRetryAfter: true, RetryAfter: 2 * time.Second}
			return "", last
		})
		if calls != 3 || err != last || time.Since(start) != 4*time.Second {
			t.Fatalf("calls=%d err=%v elapsed=%v", calls, err, time.Since(start))
		}
	})
}
