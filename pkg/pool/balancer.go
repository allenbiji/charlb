package pool

import (
	"net/url"
	"sync"
)

type Backend struct {
	Address string
	isAlive bool
	mux     sync.RWMutex
}

type Balancer interface {
	Next() *Backend
	MarkStatus(target *url.URL, alive bool)
	GetAll() []*Backend
}
