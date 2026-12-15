package examples

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/aileron-projects/go-sockopts"
)

// NewMsgHandler returns a handler that responds with msg.
func NewMsgHandler(msg string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, msg)
	})
}

// RunServer listens on addr with control applied and serves h until the server stops.
func RunServer(addr string, h http.Handler, control sockopts.ControlFunc) {
	lc := &net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			return control(network, address, c)
		},
	}

	ln, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		panic(err)
	}

	svr := &http.Server{
		Handler:     h,
		ReadTimeout: 30 * time.Second,
	}

	log.Println("starting server:", addr)
	err = svr.Serve(ln)
	log.Println("server closed:", addr, err)
}
