package server

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestRunServesUntilTheContextEnds(t *testing.T) {
	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, port, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	}()
	var response *http.Response
	var err error
	for attempt := 0; attempt < 50; attempt++ {
		if response, err = http.Get("http://127.0.0.1:" + strconv.Itoa(port)); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil || response.StatusCode != http.StatusTeapot {
		t.Fatalf("server did not answer: %v", err)
	}
	response.Body.Close()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("a graceful shutdown is not an error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the server did not stop")
	}
}
