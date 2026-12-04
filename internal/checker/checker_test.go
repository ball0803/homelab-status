package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckCountsUnder500AsUp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := New(time.Second)
	res := c.Check(context.Background(), Target{Name: "pihole", URL: srv.URL})

	if !res.OK {
		t.Fatalf("a 403 means the service answered, want up, got %+v", res)
	}
	if res.Code != http.StatusForbidden {
		t.Errorf("code = %d, want %d", res.Code, http.StatusForbidden)
	}
}

func TestCheckCounts500AsDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := New(time.Second)
	res := c.Check(context.Background(), Target{Name: "broken", URL: srv.URL})

	if res.OK {
		t.Fatalf("a 500 means the service is broken, want down, got %+v", res)
	}
}

func TestCheckReportsUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	c := New(500 * time.Millisecond)
	res := c.Check(context.Background(), Target{Name: "gone", URL: url})

	if res.OK {
		t.Fatalf("a refused connection is down, got %+v", res)
	}
	if res.Error == "" {
		t.Error("want an error message for an unreachable target")
	}
}

func TestCheckRejectsBadURL(t *testing.T) {
	c := New(time.Second)
	res := c.Check(context.Background(), Target{Name: "bad", URL: "not a url"})

	if res.OK {
		t.Fatal("a malformed url is down")
	}
	if res.Error == "" {
		t.Error("want an error message for a malformed url")
	}
}

func TestCheckAllKeepsInputOrder(t *testing.T) {
	names := []string{"a", "b", "c"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	var targets []Target
	for _, n := range names {
		targets = append(targets, Target{Name: n, URL: srv.URL})
	}

	c := New(time.Second)
	results := c.CheckAll(context.Background(), targets)

	if len(results) != len(names) {
		t.Fatalf("got %d results, want %d", len(results), len(names))
	}
	for i, r := range results {
		if r.Name != names[i] {
			t.Errorf("result %d is %q, want %q", i, r.Name, names[i])
		}
	}
}

func TestSummary(t *testing.T) {
	up, down := Summary([]Result{
		{OK: true}, {OK: false}, {OK: true},
	})
	if up != 2 || down != 1 {
		t.Errorf("up=%d down=%d, want 2 and 1", up, down)
	}
}
