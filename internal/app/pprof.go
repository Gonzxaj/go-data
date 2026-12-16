package app

import (
	"log"
	"net"
	"net/http"
	"net/http/pprof"
	"time"
)

func startPprof(addr string) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Printf("pprof disabled: listen on %s: %v", addr, err)
		return
	}
	if !ln.Addr().(*net.TCPAddr).IP.IsLoopback() {
		log.Printf("WARNING: pprof listening on non-loopback address %s — profiles are accessible without authentication", ln.Addr())
	}
	srv := &http.Server{
		Handler:           pprofMux(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("pprof listening on %s", ln.Addr())
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("pprof: %v", err)
		}
	}()
}

func pprofMux() *http.ServeMux {
	mux := http.NewServeMux()
	// Index also dispatches named profiles such as heap and goroutine.
	mux.HandleFunc("GET /debug/pprof/", pprof.Index)
	mux.HandleFunc("GET /debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("GET /debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("GET /debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("GET /debug/pprof/trace", pprof.Trace)
	return mux
}
