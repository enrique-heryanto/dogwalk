package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// A request in flight when ctx is cancelled still gets its full response.
func TestRunFinishesInFlightRequestOnShutdown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := New(nil)
	started := make(chan struct{})
	s.Engine.GET("/slow", func(c *gin.Context) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		c.String(http.StatusOK, "done")
	})

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()

	ctx, cancel := context.WithCancel(context.Background())
	runErr := make(chan error, 1)
	go func() { runErr <- s.Run(ctx, addr) }()

	var resp *http.Response
	for i := 0; i < 50; i++ { // wait for the listener
		if resp, err = http.Get("http://" + addr + "/not-a-route"); err == nil {
			resp.Body.Close()
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("server never came up: %v", err)
	}

	type result struct {
		body string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + addr + "/slow")
		if err != nil {
			got <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		got <- result{string(b), err}
	}()

	<-started
	cancel()

	r := <-got
	if r.err != nil || r.body != "done" {
		t.Fatalf("in-flight request: body %q, err %v", r.body, r.err)
	}
	if err := <-runErr; err != nil {
		t.Fatalf("Run returned %v", err)
	}
}
