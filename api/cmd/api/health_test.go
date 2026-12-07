package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func serveReady(t *testing.T, status int) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ready" {
			t.Errorf("the healthcheck must ask /ready, asked %s", r.URL.Path)
		}
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	_, port, err := net.SplitHostPort(server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PORT", port)
}

func TestHealthcheckPassesWhenTheAPIIsReady(t *testing.T) {
	serveReady(t, http.StatusOK)
	if err := dispatch(context.Background(), []string{"healthcheck"}, &strings.Builder{}); err != nil {
		t.Fatalf("a ready API is healthy, got %v", err)
	}
}

func TestHealthcheckFailsWhenTheAPIIsNotReady(t *testing.T) {
	serveReady(t, http.StatusServiceUnavailable)
	err := dispatch(context.Background(), []string{"healthcheck"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("a 503 from /ready is unhealthy and says why, got %v", err)
	}
}

func TestHealthcheckFailsWhenNothingListens(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	t.Setenv("PORT", strconv.Itoa(port))
	if err := dispatch(context.Background(), []string{"healthcheck"}, &strings.Builder{}); err == nil {
		t.Fatal("without a server the healthcheck fails")
	}
}

func TestHealthcheckNeedsThePort(t *testing.T) {
	t.Setenv("PORT", "")
	err := dispatch(context.Background(), []string{"healthcheck"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("without PORT the healthcheck fails instead of guessing, got %v", err)
	}
}

func TestHealthcheckTakesNoArguments(t *testing.T) {
	err := dispatch(context.Background(), []string{"healthcheck", "extra"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "usage: healthcheck") {
		t.Fatalf("extra arguments are rejected with the usage, got %v", err)
	}
}
