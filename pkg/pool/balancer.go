package pool

import "net/url"

type Balancer interface {
	Next() *Backend
	MarkStatus(target *url.URL, alive bool)
	GetAll() []*Backend
}
