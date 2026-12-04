package checker

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Target is one service to check.
type Target struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Result is the outcome of checking one target.
type Result struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	Code      int    `json:"code,omitempty"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

// Checker checks services over HTTP.
type Checker struct {
	Client *http.Client
}

// New returns a Checker whose requests give up after timeout.
func New(timeout time.Duration) *Checker {
	return &Checker{
		Client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				DisableKeepAlives:   true,
				MaxIdleConnsPerHost: 2,
			},
		},
	}
}

// Check hits one target and reports whether the service answered.
//
// A service counts as up when it answered at all. A 403 from a proxy or a 404
// from a service that has no root route still proves the process is listening,
// and that is the thing worth knowing about a homelab.
func (c *Checker) Check(ctx context.Context, t Target) Result {
	res := Result{Name: t.Name, URL: t.URL}

	if _, err := url.ParseRequestURI(t.URL); err != nil {
		res.Error = "bad url: " + err.Error()
		return res
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "homelab-status/0.1")

	start := time.Now()
	resp, err := c.Client.Do(req)
	res.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()

	res.Code = resp.StatusCode
	res.OK = resp.StatusCode < 500
	return res
}

// CheckAll checks every target concurrently and returns results in input order.
func (c *Checker) CheckAll(ctx context.Context, targets []Target) []Result {
	results := make([]Result, len(targets))
	var wg sync.WaitGroup

	for i, t := range targets {
		wg.Add(1)
		go func(i int, t Target) {
			defer wg.Done()
			results[i] = c.Check(ctx, t)
		}(i, t)
	}
	wg.Wait()

	return results
}

// Summary counts how many targets are up.
func Summary(results []Result) (up, down int) {
	for _, r := range results {
		if r.OK {
			up++
		} else {
			down++
		}
	}
	return up, down
}

// String renders one result for the plain text output.
func (r Result) String() string {
	if !r.OK {
		return fmt.Sprintf("%-18s DOWN  %s", r.Name, r.Error)
	}
	return fmt.Sprintf("%-18s up    %d  %dms", r.Name, r.Code, r.LatencyMS)
}
