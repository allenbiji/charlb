package engine

import (
	"io"
	"log"
	"net"
	"sync"

	"github.com/allenbiji/charlb/pkg/middleware"
	"github.com/allenbiji/charlb/pkg/pool"
)

type Proxy struct {
	balancer    pool.Balancer
	middlewares []middleware.ConnWrapper
}

func New(b pool.Balancer, mw []middleware.ConnWrapper) *Proxy {
	return &Proxy{
		balancer:    b,
		middlewares: mw,
	}
}

func (p *Proxy) HandleConnection(conn net.Conn) {
	var err error
	defer conn.Close()

	// 1. The Middleware Assembly Line
	for _, mw := range p.middlewares {
		// Pass the connection into the wrapper. It returns either a
		// decorated connection or an error.
		conn, err = mw.Wrap(conn)
		if err != nil {
			// A middleware actively rejected this connection (e.g., Rate Limiter).
			// We close whatever state the connection is in and abort.
			log.Printf("Connection dropped by middleware: %v", err)
			conn.Close()
			return
		}
	}

	// At this point, `conn` is fully decorated. It might be a TimeoutConn
	// wrapping a MetricsConn wrapping the original net.TCPConn.

	// 2. Select the Backend
	backend := p.balancer.Next()
	if backend == nil {
		log.Println("503: No healthy backends available")
		conn.Close()
		return
	}

	// 3. Dial the Upstream
	backendConn, err := net.Dial("tcp", backend.URL.Host)
	if err != nil {
		log.Printf("Failed to dial backend %s: %v", backend.URL.Host, err)
		conn.Close()
		return
	}
	defer backendConn.Close()

	// 4. Start the Bidirectional io.Copy Tunnel
	// (Using the sync.WaitGroup First-to-Fail pattern discussed earlier)
	Tunnel(conn, backendConn)
}

// Tunnel bridges two raw TCP connections bi-directionally.
func Tunnel(clientConn, backendConn net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	// Helper to ensure both connections are severed immediately when called.
	closeBoth := func() {
		clientConn.Close()
		backendConn.Close()
	}

	// Stream 1: Client -> Backend
	go func() {
		defer wg.Done()
		_, _ = io.Copy(backendConn, clientConn)
		// The moment Client -> Backend finishes or fails, sever BOTH sockets.
		// This forces Stream 2's io.Copy to unblock and return immediately.
		closeBoth()
	}()

	// Stream 2: Backend -> Client
	go func() {
		defer wg.Done()
		_, _ = io.Copy(clientConn, backendConn)
		// Similarly, if Backend closes first, sever BOTH sockets to unblock Stream 1.
		closeBoth()
	}()

	// Block here until BOTH goroutines have completely exited.
	wg.Wait()
}
