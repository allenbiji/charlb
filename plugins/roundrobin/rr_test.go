package roundrobin

import (
	"net/url"
	"sync"
	"testing"

	"github.com/allenbiji/charlb/pkg/pool"
)

func newTestBackends(t *testing.T, addrs ...string) []*pool.Backend {
	t.Helper()
	backends := make([]*pool.Backend, 0, len(addrs))
	for _, addr := range addrs {
		b, err := pool.NewBackend(addr)
		if err != nil {
			t.Fatalf("failed to construct backend %q: %v", addr, err)
		}
		backends = append(backends, b)
	}
	return backends
}

func TestRoundRobin_CyclesInOrder(t *testing.T) {
	backends := newTestBackends(t, "tcp://127.0.0.1:9001", "tcp://127.0.0.1:9002", "tcp://127.0.0.1:9003")
	rr := NewRoundRobin(backends)

	var got []string
	for i := 0; i < 6; i++ {
		got = append(got, rr.Next().URL.Host)
	}

	want := []string{
		"127.0.0.1:9002", "127.0.0.1:9003", "127.0.0.1:9001",
		"127.0.0.1:9002", "127.0.0.1:9003", "127.0.0.1:9001",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("call %d: expected %q, got %q (full sequence: %v)", i, want[i], got[i], got)
		}
	}
}

func TestRoundRobin_SkipsDeadBackend(t *testing.T) {
	backends := newTestBackends(t, "tcp://127.0.0.1:9001", "tcp://127.0.0.1:9002")
	rr := NewRoundRobin(backends)

	deadURL, _ := url.Parse("tcp://127.0.0.1:9001")
	rr.MarkStatus(deadURL, false)

	for i := 0; i < 5; i++ {
		b := rr.Next()
		if b == nil {
			t.Fatal("expected a live backend, got nil")
		}
		if b.URL.Host == "127.0.0.1:9001" {
			t.Fatalf("expected dead backend 127.0.0.1:9001 to be skipped")
		}
	}
}

func TestRoundRobin_AllDeadReturnsNil(t *testing.T) {
	backends := newTestBackends(t, "tcp://127.0.0.1:9001", "tcp://127.0.0.1:9002")
	rr := NewRoundRobin(backends)

	for _, b := range backends {
		rr.MarkStatus(b.URL, false)
	}

	if b := rr.Next(); b != nil {
		t.Fatalf("expected nil when all backends are dead, got %v", b.URL)
	}
}

func TestRoundRobin_MarkStatusUnmatchedURLIsNoop(t *testing.T) {
	backends := newTestBackends(t, "tcp://127.0.0.1:9001")
	rr := NewRoundRobin(backends)

	unrelated, _ := url.Parse("tcp://10.0.0.5:1234")
	rr.MarkStatus(unrelated, false)

	if !backends[0].IsAlive() {
		t.Fatal("expected unrelated MarkStatus call to leave existing backend alive")
	}
}

func TestRoundRobin_ConcurrentNext(t *testing.T) {
	backends := newTestBackends(t, "tcp://127.0.0.1:9001", "tcp://127.0.0.1:9002", "tcp://127.0.0.1:9003")
	rr := NewRoundRobin(backends)

	valid := make(map[string]bool, len(backends))
	for _, b := range backends {
		valid[b.URL.Host] = true
	}

	var wg sync.WaitGroup
	errCh := make(chan string, 200)
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := rr.Next()
			if b == nil || !valid[b.URL.Host] {
				errCh <- "unexpected result from Next()"
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatal(msg)
	}
}
