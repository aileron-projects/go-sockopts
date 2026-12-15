package sockopts_test

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/aileron-projects/go-sockopts"
)

// This example sets a single option on a listener.
func ExampleSetFunc_Control() {
	lc := &net.ListenConfig{
		Control: sockopts.SO_REUSEADDR.SetFunc(true).Control,
	}
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	_ = ln.Close()
}

// This example sets multiple options on a dialer.
// The options are applied in order, and it stops at the first error.
func ExampleControl() {
	d := &net.Dialer{
		Control: sockopts.Control(
			sockopts.SO_RCVBUF.SetFunc(1<<20),
			sockopts.SO_SNDBUF.SetFunc(1<<20),
		),
	}
	conn, err := d.DialContext(context.Background(), "tcp", "example.com:80")
	if err != nil {
		panic(err)
	}
	_ = conn.Close()
}

// This example checks which option failed.
func ExampleError() {
	err := fmt.Errorf("listen: %w", &sockopts.Error{Level: "SOL_SOCKET", Opt: "SO_REUSEPORT", Msg: "failed to set socket option"})

	if errors.Is(err, &sockopts.Error{Level: "SOL_SOCKET", Opt: "SO_REUSEPORT"}) {
		fmt.Println("SO_REUSEPORT could not be set")
	}

	if e, ok := errors.AsType[*sockopts.Error](err); ok {
		fmt.Println(e.Level, e.Opt)
	}
	// Output:
	// SO_REUSEPORT could not be set
	// SOL_SOCKET SO_REUSEPORT
}
