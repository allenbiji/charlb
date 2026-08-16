package health

import (
	"context"
	"net"
	"time"

	"github.com/allenbiji/charlb/pkg/pool"
)

type Checker struct {
	balancer pool.Balancer
	interval time.Duration
	timeout  time.Duration
	cancel   context.CancelFunc
}

func NewChecker(balancer pool.Balancer, interval, timeout time.Duration) *Checker {
	ctx, cancel := context.WithCancel(context.Background())
	c := &Checker{balancer: balancer, interval: interval, timeout: timeout, cancel: cancel}
	c.start(ctx)
	return c
}

func (c *Checker) start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(c.interval)
		defer ticker.Stop()

		c.probeAll()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.probeAll()
			}
		}
	}()
}

func (c *Checker) probeAll() {
	for _, b := range c.balancer.GetAll() {
		go c.probeOne(b)
	}
}

func (c *Checker) probeOne(b *pool.Backend) {
	conn, err := net.DialTimeout("tcp", b.URL.Host, c.timeout)
	if conn != nil {
		conn.Close()
	}
	c.balancer.MarkStatus(b.URL, err == nil)
}

func (c *Checker) Stop() {
	c.cancel()
}
