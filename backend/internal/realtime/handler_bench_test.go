package realtime

import (
	"bufio"
	"fmt"
	"net"
	"net/http/httptest"
	"runtime"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"

	"dogwalk/internal/middleware"
)

// hubSubscriber exposes the real hub through Subscriber, skipping Redis.
type hubSubscriber struct{ *hub }

func (s hubSubscriber) Subscribe(userID int64) (<-chan Event, func()) { return s.subscribe(userID) }

// BenchmarkStreamMemory measures what one idle open SSE connection costs the
// server: heap + goroutine stacks, over real TCP through gin and net/http.
//
//	go test ./internal/realtime -run '^$' -bench StreamMemory -benchtime 1x
//
// Clients are raw TCP conns read synchronously (no goroutine, no http.Client),
// so the client side adds only its net.Conn (a few hundred bytes) per conn.
func BenchmarkStreamMemory(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	for _, conns := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprintf("conns=%d", conns), func(b *testing.B) {
			r := gin.New()
			r.GET("/events", func(c *gin.Context) {
				id, _ := strconv.ParseInt(c.Query("u"), 10, 64)
				c.Set(middleware.ContextUserID, id) // stands in for the auth middleware
			}, NewHandler(hubSubscriber{newHub()}).Stream)
			srv := httptest.NewServer(r)
			defer srv.Close()
			addr := srv.Listener.Addr().String()

			for i := 0; i < b.N; i++ {
				before := memSnapshot()

				open := make([]net.Conn, 0, conns)
				for u := range conns {
					open = append(open, dialStream(b, addr, u))
				}

				after := memSnapshot()
				n := float64(conns)
				b.ReportMetric(float64(after.heap-before.heap)/n, "heap-B/conn")
				b.ReportMetric(float64(after.stack-before.stack)/n, "stack-B/conn")
				b.ReportMetric(float64(after.total()-before.total())/n, "total-B/conn")
				b.ReportMetric(float64(after.goroutines-before.goroutines)/n, "goroutines/conn")

				for _, c := range open {
					c.Close()
				}
			}
		})
	}
}

// dialStream opens /events as user u and returns once the ": connected"
// preamble arrives, i.e. the handler is parked in its select loop.
func dialStream(b *testing.B, addr string, u int) net.Conn {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		b.Fatal(err)
	}
	fmt.Fprintf(c, "GET /events?u=%d HTTP/1.1\r\nHost: x\r\nAccept: text/event-stream\r\n\r\n", u)
	br := bufio.NewReader(c)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			b.Fatalf("user %d: %v", u, err)
		}
		// Chunked encoding: the preamble shows up as a line of its own.
		if line == ": connected\n" {
			return c
		}
	}
}

type mem struct {
	heap, stack uint64
	goroutines  int
}

func (m mem) total() uint64 { return m.heap + m.stack }

func memSnapshot() mem {
	runtime.GC()
	runtime.GC() // second pass collects what the first one's finalizers freed
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return mem{heap: ms.HeapAlloc, stack: ms.StackInuse, goroutines: runtime.NumGoroutine()}
}
