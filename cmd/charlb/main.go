package main

import (
	"flag"
	"log"
	"net"
	"strings"
	"time"

	"github.com/allenbiji/charlb/internal/engine"
	"github.com/allenbiji/charlb/internal/health"
	"github.com/allenbiji/charlb/pkg/middleware"
	"github.com/allenbiji/charlb/pkg/pool"
	"github.com/allenbiji/charlb/plugins/roundrobin"
)

func main() {
	backendsFlag := flag.String("backends", "tcp://127.0.0.1:9001,tcp://127.0.0.1:9002",
		"comma-separated list of backend addresses")
	listenAddr := flag.String("listen", ":9080", "address for charlb to listen on")
	healthInterval := flag.Duration("health-interval", 5*time.Second, "health check interval")
	healthTimeout := flag.Duration("health-timeout", 2*time.Second, "health check dial timeout")
	flag.Parse()

	var backends []*pool.Backend
	for _, raw := range strings.Split(*backendsFlag, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		b, err := pool.NewBackend(raw)
		if err != nil {
			log.Fatalf("invalid backend address %q: %v", raw, err)
		}
		backends = append(backends, b)
	}
	if len(backends) == 0 {
		log.Fatal("no backends configured")
	}

	balancer := roundrobin.NewRoundRobin(backends)

	checker := health.NewChecker(balancer, *healthInterval, *healthTimeout)
	defer checker.Stop()

	var middlewares []middleware.ConnWrapper

	proxy := engine.New(balancer, middlewares)

	ln, err := net.Listen("tcp", *listenAddr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", *listenAddr, err)
	}
	defer ln.Close()
	log.Printf("charlb listening on %s, balancing across %d backend(s)", *listenAddr, len(backends))

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			return
		}
		go proxy.HandleConnection(conn)
	}
}
