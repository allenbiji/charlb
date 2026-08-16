package roundrobin

import (
	"net/url"
	"sync/atomic"

	"github.com/allenbiji/charlb/pkg/pool"
)

type RoundRobin struct {
	backends []*pool.Backend
	counter  uint64
}

func NewRoundRobin(backends []*pool.Backend) *RoundRobin {
	return &RoundRobin{backends: backends}
}

func (rr *RoundRobin) Next() *pool.Backend {
	n := len(rr.backends)
	if n == 0 {
		return nil
	}
	for i := 0; i < n; i++ {
		idx := atomic.AddUint64(&rr.counter, 1)
		b := rr.backends[idx%uint64(n)]
		if b.IsAlive() {
			return b
		}
	}
	return nil
}

func (rr *RoundRobin) MarkStatus(target *url.URL, alive bool) {
	for _, b := range rr.backends {
		if b.URL.String() == target.String() {
			b.SetAlive(alive)
			return
		}
	}
}

func (rr *RoundRobin) GetAll() []*pool.Backend {
	return rr.backends
}
