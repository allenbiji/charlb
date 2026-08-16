package pool

import (
	"sync"
	"testing"
)

func TestNewBackend_SchemePrefixed(t *testing.T) {
	b, err := NewBackend("tcp://127.0.0.1:9001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.URL.Host != "127.0.0.1:9001" {
		t.Fatalf("expected host %q, got %q", "127.0.0.1:9001", b.URL.Host)
	}
}

func TestNewBackend_BareHostPort(t *testing.T) {
	b, err := NewBackend("127.0.0.1:9001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if b.URL.Host != "127.0.0.1:9001" {
		t.Fatalf("expected host %q, got %q", "127.0.0.1:9001", b.URL.Host)
	}
}

func TestNewBackend_Malformed(t *testing.T) {
	_, err := NewBackend("%zz")
	if err == nil {
		t.Fatal("expected an error for a malformed address, got nil")
	}
}

func TestBackend_IsAliveDefaultsTrue(t *testing.T) {
	b, err := NewBackend("127.0.0.1:9001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !b.IsAlive() {
		t.Fatal("expected a newly constructed backend to be alive by default")
	}
}

func TestBackend_SetAliveRoundTrip(t *testing.T) {
	b, err := NewBackend("127.0.0.1:9001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b.SetAlive(false)
	if b.IsAlive() {
		t.Fatal("expected backend to be marked dead")
	}
	b.SetAlive(true)
	if !b.IsAlive() {
		t.Fatal("expected backend to be marked alive again")
	}
}

func TestBackend_ConcurrentAccess(t *testing.T) {
	b, err := NewBackend("127.0.0.1:9001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func(alive bool) {
			defer wg.Done()
			b.SetAlive(alive)
		}(i%2 == 0)
		go func() {
			defer wg.Done()
			_ = b.IsAlive()
		}()
	}
	wg.Wait()
}
