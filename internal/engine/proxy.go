package engine

import (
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
