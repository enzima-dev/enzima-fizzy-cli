package commands

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// retryTransport fills the gaps of the SDK's own retry loop, which retries
// 429/5xx only for idempotent methods and never retries network errors:
//   - network errors on idempotent methods (GET/HEAD/PUT/PATCH/DELETE)
//   - 429 on POST — the server refused the request, so it is safe to resend
type retryTransport struct {
	inner     http.RoundTripper
	attempts  int
	baseDelay time.Duration
	maxDelay  time.Duration
	sleep     func(ctx context.Context, d time.Duration) error
}

func newRetryTransport(inner http.RoundTripper) *retryTransport {
	return &retryTransport{inner: inner, attempts: 3, baseDelay: 500 * time.Millisecond, maxDelay: 30 * time.Second, sleep: sleepContext}
}

// RoundTrip sends the request, resending it while the failure is retryable.
func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	for attempt := 1; ; attempt++ {
		resp, err := t.inner.RoundTrip(req)

		if attempt >= t.attempts || !t.retryable(req, resp, err) {
			return resp, err
		}

		next, rewindErr := rewind(req)
		if rewindErr != nil {
			return resp, err
		}

		delay := t.delay(attempt, resp)
		if resp != nil {
			_ = resp.Body.Close()
		}
		if sleepErr := t.sleep(req.Context(), delay); sleepErr != nil {
			return nil, sleepErr
		}
		req = next
	}
}

func (t *retryTransport) retryable(req *http.Request, resp *http.Response, err error) bool {
	if err != nil {
		return idempotentMethod(req.Method) && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
	}
	return req.Method == http.MethodPost && resp.StatusCode == http.StatusTooManyRequests
}

func (t *retryTransport) delay(attempt int, resp *http.Response) time.Duration {
	if resp != nil {
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds > 0 {
			return min(time.Duration(seconds)*time.Second, t.maxDelay)
		}
	}
	return min(t.baseDelay<<(attempt-1), t.maxDelay)
}

// newHTTPTransport mirrors the SDK's default transport, which WithTransport replaces.
func newHTTPTransport() http.RoundTripper {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	t := base.Clone()
	t.MaxIdleConns = 100
	t.MaxIdleConnsPerHost = 10
	t.IdleConnTimeout = 90 * time.Second
	return t
}

func idempotentMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func rewind(req *http.Request) (*http.Request, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}
	if req.GetBody == nil {
		return nil, errors.New("request body cannot be replayed")
	}

	body, err := req.GetBody()
	if err != nil {
		return nil, err
	}
	next := req.Clone(req.Context())
	next.Body = body
	return next, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
