package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestReadinessHTTPProbesOverlap(t *testing.T) {
	var arrived sync.WaitGroup
	arrived.Add(2)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		arrived.Done()
		select {
		case <-release:
			if r.URL.Path == "/cart" {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	go func() {
		arrived.Wait()
		close(release)
	}()
	checker := &ReadinessChecker{
		services:   []Downstream{DownstreamAuth, DownstreamCart},
		httpClient: server.Client(),
		httpTargets: map[Downstream]HTTPHealthTarget{
			DownstreamAuth: {URL: server.URL, Path: "/auth"},
			DownstreamCart: {URL: server.URL, Path: "/cart"},
		},
	}
	report := checker.Check(context.Background())
	if len(report) != 2 || report[DownstreamAuth].Status != HealthStatusServing ||
		report[DownstreamCart].Status != HealthStatusUnavailable || report.Ready() {
		t.Fatalf("unexpected readiness report: %+v", report)
	}
}
