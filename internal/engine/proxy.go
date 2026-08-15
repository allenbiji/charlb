package engine

import (
	"io"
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
