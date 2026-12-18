// Package metrics counts requests per route and status class.
//
// It has no unit tests on purpose: the integration run in scripts/integration.sh
// is what covers it, which shows up in the merged gostanbul report.
package metrics

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Counter counts handled requests.
type Counter struct {
	mu     sync.Mutex
	counts map[string]int
}

// NewCounter returns an empty counter.
func NewCounter() *Counter { return &Counter{counts: map[string]int{}} }

// Middleware counts every request next serves, keyed by route pattern and status class.
func (c *Counter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		c.mu.Lock()
		c.counts[fmt.Sprintf("%s %dxx", route, rec.status/100)]++
		c.mu.Unlock()
	})
}

// ServeHTTP writes the counts as plain text, one "route class count" per line.
func (c *Counter) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	c.mu.Lock()
	lines := make([]string, 0, len(c.counts))
	for k, n := range c.counts {
		lines = append(lines, fmt.Sprintf("%s %d", k, n))
	}
	c.mu.Unlock()
	slices.Sort(lines)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, strings.Join(lines, "\n"))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}
