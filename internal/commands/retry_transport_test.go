package commands

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// step scripts one round trip: a network error, or a status with an optional Retry-After.
type step struct {
	status     int
	retryAfter string
	netErr     bool
}

type scriptedTransport struct {
	steps  []step
	bodies []string
}

func (s *scriptedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		data, _ := io.ReadAll(req.Body)
		s.bodies = append(s.bodies, string(data))
	}

	next := s.steps[0]
	if len(s.steps) > 1 {
		s.steps = s.steps[1:]
	}
	if next.netErr {
		return nil, errors.New("connection reset by peer")
	}

	resp := &http.Response{StatusCode: next.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}
	if next.retryAfter != "" {
		resp.Header.Set("Retry-After", next.retryAfter)
	}
	return resp, nil
}

func newTestRetryTransport(steps ...step) (*retryTransport, *scriptedTransport, *[]time.Duration) {
	var delays []time.Duration
	inner := &scriptedTransport{steps: steps}
	transport := newRetryTransport(inner)
	transport.sleep = func(_ context.Context, d time.Duration) error {
		delays = append(delays, d)
		return nil
	}
	return transport, inner, &delays
}

func newTestRequest(ctx context.Context, t *testing.T, method, body string) *http.Request {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, "https://api.example.com/1/cards/1", reader)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func roundTrip(transport http.RoundTripper, req *http.Request) (int, error) {
	resp, err := transport.RoundTrip(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func TestRetryTransport(t *testing.T) {
	ctx := context.Background()

	t.Run("retries network errors on PATCH and replays the body", func(t *testing.T) {
		transport, inner, delays := newTestRetryTransport(step{netErr: true}, step{status: 200})

		code, err := roundTrip(transport, newTestRequest(ctx, t, http.MethodPatch, `{"epic":{}}`))

		if err != nil || code != 200 {
			t.Fatalf("expected success after retry, got %d / %v", code, err)
		}
		if len(inner.bodies) != 2 || inner.bodies[1] != `{"epic":{}}` {
			t.Errorf("expected the body to be replayed, got %v", inner.bodies)
		}
		if len(*delays) != 1 || (*delays)[0] != 500*time.Millisecond {
			t.Errorf("expected one 500ms backoff, got %v", *delays)
		}
	})

	t.Run("does not retry network errors on POST", func(t *testing.T) {
		transport, inner, _ := newTestRetryTransport(step{netErr: true}, step{status: 200})

		_, err := roundTrip(transport, newTestRequest(ctx, t, http.MethodPost, `{}`))

		if err == nil || len(inner.bodies) != 1 {
			t.Errorf("expected a single failed attempt, got %d attempts / %v", len(inner.bodies), err)
		}
	})

	t.Run("retries 429 on POST honoring Retry-After", func(t *testing.T) {
		transport, _, delays := newTestRetryTransport(step{status: 429, retryAfter: "2"}, step{status: 201})

		code, err := roundTrip(transport, newTestRequest(ctx, t, http.MethodPost, `{"tag_title":"x"}`))

		if err != nil || code != 201 {
			t.Fatalf("expected 201 after retry, got %d / %v", code, err)
		}
		if (*delays)[0] != 2*time.Second {
			t.Errorf("expected Retry-After delay, got %v", *delays)
		}
	})

	t.Run("leaves 429 on PATCH to the SDK", func(t *testing.T) {
		transport, _, _ := newTestRetryTransport(step{status: 429}, step{status: 200})

		code, _ := roundTrip(transport, newTestRequest(ctx, t, http.MethodPatch, `{}`))

		if code != 429 {
			t.Errorf("expected the 429 to pass through, got %d", code)
		}
	})

	t.Run("gives up after the last attempt", func(t *testing.T) {
		transport, _, delays := newTestRetryTransport(step{netErr: true})

		_, err := roundTrip(transport, newTestRequest(ctx, t, http.MethodGet, ""))

		if err == nil || len(*delays) != 2 {
			t.Errorf("expected 3 attempts and an error, got %d delays / %v", len(*delays), err)
		}
		if (*delays)[1] != time.Second {
			t.Errorf("expected exponential backoff, got %v", *delays)
		}
	})

	t.Run("stops when the context is cancelled", func(t *testing.T) {
		transport := newRetryTransport(&scriptedTransport{steps: []step{{netErr: true}}})
		cancelled, cancel := context.WithCancel(ctx)
		cancel()

		_, err := roundTrip(transport, newTestRequest(cancelled, t, http.MethodGet, ""))

		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	})

	t.Run("does not retry a body it cannot replay", func(t *testing.T) {
		transport, inner, _ := newTestRetryTransport(step{netErr: true}, step{status: 200})
		req := newTestRequest(ctx, t, http.MethodPatch, `{}`)
		req.GetBody = nil

		_, err := roundTrip(transport, req)

		if err == nil || len(inner.bodies) != 1 {
			t.Errorf("expected the original error after one attempt, got %d / %v", len(inner.bodies), err)
		}
	})
}

func TestRetryTransportHelpers(t *testing.T) {
	t.Run("a body whose replay fails is not retried", func(t *testing.T) {
		transport, inner, _ := newTestRetryTransport(step{netErr: true}, step{status: 200})
		req := newTestRequest(context.Background(), t, http.MethodPatch, `{}`)
		req.GetBody = func() (io.ReadCloser, error) { return nil, errors.New("gone") }

		_, err := roundTrip(transport, req)

		if err == nil || len(inner.bodies) != 1 {
			t.Errorf("expected the original error after one attempt, got %d / %v", len(inner.bodies), err)
		}
	})

	t.Run("sleepContext waits for the timer", func(t *testing.T) {
		if err := sleepContext(context.Background(), time.Millisecond); err != nil {
			t.Errorf("expected nil, got %v", err)
		}
	})

	t.Run("newHTTPTransport falls back when the default transport was replaced", func(t *testing.T) {
		original := http.DefaultTransport
		t.Cleanup(func() { http.DefaultTransport = original })

		if _, ok := newHTTPTransport().(*http.Transport); !ok {
			t.Error("expected a cloned *http.Transport")
		}

		http.DefaultTransport = &scriptedTransport{}
		if newHTTPTransport() != http.DefaultTransport {
			t.Error("expected the replaced default transport")
		}
	})
}
