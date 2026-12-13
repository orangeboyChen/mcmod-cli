// File: internal/netutil/backoff_test.go
// Created: 2026-12-09
// Description: Ginkgo tests for internal/netutil/backoff.go (DoWithRetry, GetWithRetry, retry policies, label helpers).

package netutil

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	ginkgo "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

type (

	// Pre-jitter cap is 2s; jitter adds up to 25%, so 2.5s is the
	// documented upper bound. Allow a 3s ceiling for safety.

	// Smoke test: just call it and assert it returns.

	// MaxDelay (100ms) + jitter range - MaxDelay/4, so the upper bound
	// is roughly 175ms. The pre-jitter cap is exactly MaxDelay.

	// Either returns or gives up — the key is the Retry-After path runs.
	// we get the last 429 response.

	errorReader struct{}
	brokenBody  struct{}
)

var (
	_ = ginkgo.Describe("shouldRetry", func() {
		ginkgo.It("does not retry on 2xx and 4xx (except 408/429)", func() {
			gomega.Expect(shouldRetry(http.StatusOK)).To(gomega.BeFalse())
			gomega.Expect(shouldRetry(http.StatusBadRequest)).To(gomega.BeFalse())
			gomega.Expect(shouldRetry(http.StatusNotFound)).To(gomega.BeFalse())
		})

		ginkgo.It("retries on 5xx and rate-limit responses", func() {
			gomega.Expect(shouldRetry(http.StatusForbidden)).To(gomega.BeTrue())
			gomega.Expect(shouldRetry(http.StatusTooManyRequests)).To(gomega.BeTrue())
			gomega.Expect(shouldRetry(http.StatusInternalServerError)).To(gomega.BeTrue())
			gomega.Expect(shouldRetry(http.StatusBadGateway)).To(gomega.BeTrue())
			gomega.Expect(shouldRetry(http.StatusServiceUnavailable)).To(gomega.BeTrue())
		})
	})

	_ = ginkgo.Describe("DoWithRetry", func() {
		ginkgo.It("uses the default client when none is supplied", func() {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			ginkgo.DeferCleanup(srv.Close)
			resp, attempts, err := GetWithRetry(nil, srv.URL, RetryConfig{MaxAttempts: 1})
			gomega.Expect(err).To(gomega.Succeed())
			gomega.Expect(attempts).To(gomega.Equal(1))
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusOK))
			gomega.Expect(resp.Body.Close()).To(gomega.Succeed())
		})

		ginkgo.It("returns the response on the first try when the server is healthy", func() {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, err := io.WriteString(w, "ok")
				gomega.Expect(err).To(gomega.Succeed())
			}))
			ginkgo.DeferCleanup(srv.Close)

			req, ignoredErr42 := http.NewRequest("GET", srv.URL, http.NoBody)
			gomega.Expect(ignoredErr42).NotTo(gomega.HaveOccurred())
			resp, attempts, err := DoWithRetry(http.DefaultClient, req, RetryConfig{MaxAttempts: 3, BaseDelay: time.Millisecond})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(attempts).To(gomega.Equal(1))
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusOK))
		})

		ginkgo.It("retries until the server returns a success", func() {
			var calls int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				if calls < 3 {
					w.WriteHeader(http.StatusTooManyRequests)
					return
				}
				w.WriteHeader(http.StatusOK)
			}))
			ginkgo.DeferCleanup(srv.Close)

			req, ignoredErr61 := http.NewRequest("GET", srv.URL, http.NoBody)
			gomega.Expect(ignoredErr61).NotTo(gomega.HaveOccurred())
			resp, attempts, err := DoWithRetry(http.DefaultClient, req, RetryConfig{MaxAttempts: 5, BaseDelay: time.Millisecond})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(calls).To(gomega.Equal(3))
			gomega.Expect(attempts).To(gomega.Equal(3))
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusOK))
		})

		ginkgo.It("gives up after MaxAttempts and returns the last response", func() {
			var calls int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.WriteHeader(http.StatusForbidden)
			}))
			ginkgo.DeferCleanup(srv.Close)

			req, ignoredErr77 := http.NewRequest("GET", srv.URL, http.NoBody)
			gomega.Expect(ignoredErr77).NotTo(gomega.HaveOccurred())
			resp, attempts, err := DoWithRetry(http.DefaultClient, req, RetryConfig{MaxAttempts: 3, BaseDelay: time.Millisecond})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(calls).To(gomega.Equal(3))
			gomega.Expect(attempts).To(gomega.Equal(3))
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusForbidden))
		})

		ginkgo.It("returns an error when the network is unreachable", func() {
			req, ignoredErr86 := http.NewRequest("GET", "http://127.0.0.1:1/never", http.NoBody)
			gomega.Expect(ignoredErr86).NotTo(gomega.HaveOccurred())
			_, attempts, err := DoWithRetry(http.DefaultClient, req, RetryConfig{MaxAttempts: 2, BaseDelay: time.Millisecond})
			gomega.Expect(err).To(gomega.HaveOccurred())
			gomega.Expect(attempts).To(gomega.Equal(2))
		})

		ginkgo.It("falls back to defaults when the config is zero", func() {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			ginkgo.DeferCleanup(srv.Close)
			req, ignoredErr97 := http.NewRequest("GET", srv.URL, http.NoBody)
			gomega.Expect(ignoredErr97).NotTo(gomega.HaveOccurred())
			resp, _, err := DoWithRetry(http.DefaultClient, req, RetryConfig{})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusOK))
		})
	})

	_ = ginkgo.Describe("GetWithRetry", func() {
		ginkgo.It("returns the response on the first try", func() {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, err := io.WriteString(w, "ok")
				gomega.Expect(err).To(gomega.Succeed())
			}))
			ginkgo.DeferCleanup(srv.Close)
			resp, attempts, err := GetWithRetry(http.DefaultClient, srv.URL, RetryConfig{MaxAttempts: 2, BaseDelay: time.Millisecond})
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusOK))
			gomega.Expect(attempts).To(gomega.Equal(1))
		})

		ginkgo.It("returns an error for a malformed URL", func() {
			_, _, err := GetWithRetry(http.DefaultClient, "://not-a-url", RetryConfig{MaxAttempts: 1})
			gomega.Expect(err).To(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("retryAfter", func() {
		ginkgo.It("parses a Retry-After header in seconds", func() {
			resp := &http.Response{Header: http.Header{}}
			resp.Header.Set("Retry-After", "2")
			gomega.Expect(retryAfter(resp)).To(gomega.Equal(2 * time.Second))
		})

		ginkgo.It("parses a Retry-After header as an HTTP date in the future", func() {
			resp := &http.Response{Header: http.Header{}}
			future := time.Now().Add(2 * time.Hour).UTC().Format(http.TimeFormat)
			resp.Header.Set("Retry-After", future)
			gomega.Expect(retryAfter(resp)).To(gomega.BeNumerically(">", 0))
		})

		ginkgo.It("returns zero when the header is missing", func() {
			resp := &http.Response{Header: http.Header{}}
			gomega.Expect(retryAfter(resp)).To(gomega.Equal(time.Duration(0)))
		})

		ginkgo.It("returns zero for negative seconds", func() {
			resp := &http.Response{Header: http.Header{}}
			resp.Header.Set("Retry-After", "-5")
			gomega.Expect(retryAfter(resp)).To(gomega.Equal(time.Duration(0)))
		})

		ginkgo.It("returns zero for an unparseable value", func() {
			resp := &http.Response{Header: http.Header{}}
			resp.Header.Set("Retry-After", "not-a-date-or-number")
			gomega.Expect(retryAfter(resp)).To(gomega.Equal(time.Duration(0)))
		})
	})

	_ = ginkgo.Describe("computeDelay and sleepBackoff", func() {
		ginkgo.It("caps the pre-jitter delay at MaxDelay and lets jitter push it slightly above", func() {
			cfg := RetryConfig{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: 2 * time.Second}
			for i := 1; i < 5; i++ {
				got := computeDelay(cfg, i, 0)

				gomega.Expect(got).To(gomega.BeNumerically("<=", 3*time.Second))
			}
		})

		ginkgo.It("adds the extra duration to the computed delay", func() {
			cfg := RetryConfig{MaxAttempts: 1, BaseDelay: time.Millisecond}
			got := computeDelay(cfg, 1, 50*time.Millisecond)
			gomega.Expect(got).To(gomega.BeNumerically(">=", 50*time.Millisecond))
		})

		ginkgo.It("sleepBackoff does not panic with a tiny delay", func() {
			gomega.Expect(func() {
				sleepBackoff(RetryConfig{MaxAttempts: 1, BaseDelay: time.Millisecond}, 1, 0)
			}).NotTo(gomega.Panic())
		})
	})

	_ = ginkgo.Describe("labelForRequest", func() {
		ginkgo.It("returns the X-Netutil-Label header when set", func() {
			req, ignoredErr182 := http.NewRequest("GET", "http://x.example/y", http.NoBody)
			gomega.Expect(ignoredErr182).NotTo(gomega.HaveOccurred())
			req.Header.Set("X-Netutil-Label", "my-label")
			gomega.Expect(labelForRequest(req)).To(gomega.Equal("my-label"))
		})

		ginkgo.It("falls back to the URL host when no header is set", func() {
			req, ignoredErr188 := http.NewRequest("GET", "http://x.example/y", http.NoBody)
			gomega.Expect(ignoredErr188).NotTo(gomega.HaveOccurred())
			gomega.Expect(labelForRequest(req)).To(gomega.ContainSubstring("x.example"))
		})
	})

	_ = ginkgo.Describe("readBodyPreview", func() {
		ginkgo.It("logs both drain and close failures", func() {
			var messages []string
			previous := Logf
			Logf = func(format string, args ...any) { messages = append(messages, fmt.Sprintf(format, args...)) }
			ginkgo.DeferCleanup(func() { Logf = previous })
			gomega.Expect(drainResponse(brokenBody{}, "test")).To(gomega.BeEmpty())
			gomega.Expect(strings.Join(messages, "\n")).To(gomega.ContainSubstring("drain response"))
			gomega.Expect(strings.Join(messages, "\n")).To(gomega.ContainSubstring("close response"))
		})

		ginkgo.It("returns the first n bytes of a non-empty body", func() {
			body := strings.NewReader("hello world")
			gomega.Expect(readBodyPreview(body, 5)).To(gomega.Equal("hello"))
		})

		ginkgo.It("returns an empty string for a nil body", func() {
			gomega.Expect(readBodyPreview(nil, 5)).To(gomega.BeEmpty())
		})
	})

	_ = ginkgo.Describe("SetDefaultRetry", func() {
		ginkgo.It("overrides DefaultRetry and restores it on the returned func", func() {
			original := DefaultRetry
			restore := SetDefaultRetry(RetryConfig{MaxAttempts: 7, BaseDelay: 7 * time.Millisecond})
			gomega.Expect(DefaultRetry.MaxAttempts).To(gomega.Equal(7))
			restore()
			gomega.Expect(DefaultRetry.MaxAttempts).To(gomega.Equal(original.MaxAttempts))
		})
	})

	_ = ginkgo.Describe("RetryConfig.withDefaults", func() {
		ginkgo.It("fills in defaults when the config is zero", func() {
			c := RetryConfig{}.withDefaults()
			gomega.Expect(c.MaxAttempts).To(gomega.BeNumerically(">=", 1))
			gomega.Expect(c.BaseDelay).To(gomega.BeNumerically(">", 0))
		})

		ginkgo.It("preserves explicitly set values", func() {
			c := RetryConfig{MaxAttempts: 3, BaseDelay: 5 * time.Millisecond, MaxDelay: 100 * time.Millisecond}.withDefaults()
			gomega.Expect(c.MaxAttempts).To(gomega.Equal(3))
			gomega.Expect(c.BaseDelay).To(gomega.Equal(5 * time.Millisecond))
			gomega.Expect(c.MaxDelay).To(gomega.Equal(100 * time.Millisecond))
		})
	})

	_ = ginkgo.Describe("computeDelay extra branches", func() {
		ginkgo.It("caps delay at MaxDelay when delay exceeds it", func() {
			cfg := RetryConfig{BaseDelay: time.Second, MaxDelay: 100 * time.Millisecond}
			d := computeDelay(cfg, 5, 0)

			gomega.Expect(d).To(gomega.BeNumerically("<=", 200*time.Millisecond))
		})

		ginkgo.It("returns extra added to base when attempt is 1 and base is small", func() {
			cfg := RetryConfig{BaseDelay: 1 * time.Millisecond, MaxDelay: 10 * time.Second}
			d := computeDelay(cfg, 1, 50*time.Millisecond)
			gomega.Expect(d).To(gomega.BeNumerically(">=", 50*time.Millisecond))
		})
	})

	_ = ginkgo.Describe("DoWithRetry readBodyPreview", func() {
		ginkgo.It("readBodyPreview returns empty for nil body", func() {
			gomega.Expect(readBodyPreview(nil, 10)).To(gomega.BeEmpty())
		})

		ginkgo.It("readBodyPreview reads up to n bytes", func() {
			body := strings.NewReader(strings.Repeat("a", 100))
			got := readBodyPreview(body, 10)
			gomega.Expect(got).To(gomega.HaveLen(10))
		})
	})

	_ = ginkgo.Describe("DoWithRetry transient then success", func() {
		ginkgo.It("logs success on attempt > 1 when transient status recovers", func() {
			var attempts int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				attempts++
				if attempts == 1 {
					w.WriteHeader(http.StatusServiceUnavailable)
					_, err := w.Write([]byte("transient"))
					gomega.Expect(err).To(gomega.Succeed())
					return
				}
				w.WriteHeader(http.StatusOK)
				_, err := w.Write([]byte("ok"))
				gomega.Expect(err).To(gomega.Succeed())
			}))
			ginkgo.DeferCleanup(srv.Close)
			req, ignoredErr271 := http.NewRequest("GET", srv.URL, http.NoBody)
			gomega.Expect(ignoredErr271).NotTo(gomega.HaveOccurred())
			cfg := RetryConfig{MaxAttempts: 3, BaseDelay: time.Millisecond}
			resp, n, err := DoWithRetry(http.DefaultClient, req, cfg)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			gomega.Expect(n).To(gomega.Equal(2))
			gomega.Expect(resp.StatusCode).To(gomega.Equal(http.StatusOK))
		})

		ginkgo.It("honors Retry-After header when present on transient response", func() {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
			}))
			ginkgo.DeferCleanup(srv.Close)
			req, ignoredErr285 := http.NewRequest("GET", srv.URL, http.NoBody)
			gomega.Expect(ignoredErr285).NotTo(gomega.HaveOccurred())
			cfg := RetryConfig{MaxAttempts: 2, BaseDelay: time.Millisecond}
			_, _, err := DoWithRetry(http.DefaultClient, req, cfg)

			gomega.Expect(err).NotTo(gomega.HaveOccurred())
		})
	})

	_ = ginkgo.Describe("readBodyPreview edge cases", func() {
		ginkgo.It("returns empty when read returns error", func() {
			r := io.NopCloser(errorReader{})
			gomega.Expect(readBodyPreview(r, 10)).To(gomega.BeEmpty())
		})

		ginkgo.It("returns the body as-is when within n bytes", func() {
			gomega.Expect(readBodyPreview(strings.NewReader("hello world"), 64)).To(gomega.Equal("hello world"))
		})
	})
)

func (errorReader) Read(_ []byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func (brokenBody) Read(_ []byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func (brokenBody) Close() error { return io.ErrClosedPipe }
