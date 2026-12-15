package sockopts

import (
	"cmp"
	"syscall"
)

// SetFunc sets a socket option on the socket fd.
// Its Control method can be used as [net.ListenConfig.Control] or [net.Dialer.Control].
type SetFunc func(fd uintptr) error

// ControlFunc has the signature of [net.ListenConfig.Control] and [net.Dialer.Control].
// It is called with the raw connection before the socket is bound or connected.
type ControlFunc func(network, address string, conn syscall.RawConn) error

// Control applies f to the socket of conn.
func (f SetFunc) Control(network, address string, conn syscall.RawConn) (err error) {
	conErr := conn.Control(func(fd uintptr) {
		if err = f(fd); err != nil {
			return // Fail fast.
		}
	})
	return cmp.Or(err, conErr)
}

// SetFuncs is a list of [SetFunc]s.
// Its Control method can be used as [net.ListenConfig.Control] or [net.Dialer.Control].
type SetFuncs []SetFunc

// Control applies the functions in fs to the socket of conn in order.
// It stops at the first error.
func (fs SetFuncs) Control(network, address string, conn syscall.RawConn) (err error) {
	conErr := conn.Control(func(fd uintptr) {
		for _, f := range fs {
			if err = f(fd); err != nil {
				return // Fail fast.
			}
		}
	})
	return cmp.Or(err, conErr)
}

// Control returns a [ControlFunc] that applies fs in order and stops at the first error.
// It is shorthand for SetFuncs(fs).Control.
func Control(fs ...SetFunc) ControlFunc {
	return SetFuncs(fs).Control
}
