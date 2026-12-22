package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 2 * time.Minute
	// shutdownGrace stays under the 10 s `docker stop` waits before SIGKILL.
	shutdownGrace = 8 * time.Second
)

// newServer has no ReadTimeout or WriteTimeout on purpose: they would cut
// backups, downloads, uploads and live connections. Request bodies are bounded
// by middleware.LimitBody.
func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: readHeaderTimeout, IdleTimeout: idleTimeout}
}

// serve runs srv on l until ctx ends, then shuts down: the listener closes,
// in-flight requests and the drains (background work) get grace to finish.
func serve(ctx context.Context, srv *http.Server, l net.Listener, grace time.Duration, drains ...func(context.Context)) error {
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Println("shutting down")
	stop, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	var wg sync.WaitGroup
	for _, drain := range drains {
		wg.Add(1)
		go func() {
			defer wg.Done()
			drain(stop)
		}()
	}
	if err := srv.Shutdown(stop); err != nil {
		log.Printf("shutdown: %v, closing the remaining connections", err)
		_ = srv.Close()
	}
	wg.Wait()
	return nil
}

// waitFor blocks until done is closed or ctx ends.
func waitFor(ctx context.Context, done <-chan struct{}) {
	select {
	case <-done:
	case <-ctx.Done():
	}
}
