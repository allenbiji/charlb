package health

import (
	"net"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/allenbiji/charlb/pkg/pool"
)

type fakeBalancer struct {
	mu       sync.Mutex
	backends []*pool.Backend
}

func (f *fakeBalancer) Next() *pool.Backend { return nil }

func (f *fakeBalancer) MarkStatus(target *url.URL, alive bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, b := range f.backends {
		if b.URL.String() == target.String() {
			b.SetAlive(alive)
		}
	}
}

func (f *fakeBalancer) GetAll() []*pool.Backend {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.backends
}

func waitFor(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}

func TestChecker_MarksDeadBackendAfterListenerCloses(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start fake backend listener: %v", err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	b, err := pool.NewBackend("tcp://" + ln.Addr().String())
	if err != nil {
		t.Fatalf("failed to construct backend: %v", err)
	}
	balancer := &fakeBalancer{backends: []*pool.Backend{b}}

	checker := NewChecker(balancer, 20*time.Millisecond, 50*time.Millisecond)
	defer checker.Stop()

	waitFor(t, 2*time.Second, b.IsAlive)

	ln.Close()

	waitFor(t, 2*time.Second, func() bool { return !b.IsAlive() })
}
