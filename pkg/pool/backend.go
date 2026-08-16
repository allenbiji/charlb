package pool

import (
	"net/url"
	"sync"
)

type Backend struct {
	URL     *url.URL
	isAlive bool
	mux     sync.RWMutex
}

// NewBackend parses rawAddr into a Backend. Bare "host:port" values (no
// scheme) are normalized to "tcp://host:port" since url.Parse won't
// populate Host for an unscheme'd value.
func NewBackend(rawAddr string) (*Backend, error) {
	u, err := url.Parse(rawAddr)
	if err != nil || u.Host == "" {
		u, err = url.Parse("tcp://" + rawAddr)
		if err != nil {
			return nil, err
		}
	}
	return &Backend{URL: u, isAlive: true}, nil
}

func (b *Backend) IsAlive() bool {
	b.mux.RLock()
	defer b.mux.RUnlock()
	return b.isAlive
}

func (b *Backend) SetAlive(alive bool) {
	b.mux.Lock()
	defer b.mux.Unlock()
	b.isAlive = alive
}
