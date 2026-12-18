// Command bookmarks runs the bookmarks HTTP API.
package main

import (
	"context"
	"flag"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lokielse/gostanbul-example/internal/api"
	"github.com/lokielse/gostanbul-example/internal/metrics"
	"github.com/lokielse/gostanbul-example/internal/store"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()

	counter := metrics.NewCounter()
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", counter)
	mux.HandleFunc("GET /version", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, version+"\n") })
	mux.Handle("/", counter.Middleware(api.New(store.New())))

	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	// Shut down cleanly on SIGINT/SIGTERM. Returning from main (instead of being
	// killed) is what lets a binary built with -cover write its GOCOVERDIR data.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Printf("listening on http://%s", *addr)

	select {
	case err := <-errc:
		log.Fatal(err)
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Print(err)
	}
	log.Print("stopped")
}
