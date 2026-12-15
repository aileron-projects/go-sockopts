//go:build windows

package sockopts

import (
	"golang.org/x/sys/windows"
)

// Protocol levels.
const (
	SOL_SOCKET   = windows.SOL_SOCKET
	IPPROTO_IP   = windows.IPPROTO_IP
	IPPROTO_IPV6 = windows.IPPROTO_IPV6
	IPPROTO_TCP  = windows.IPPROTO_TCP
	IPPROTO_UDP  = windows.IPPROTO_UDP
)

// SO_REUSEPORT is an alias of SO_REUSEADDR, provided for portability.
//
// Note that the semantics are different from SO_REUSEPORT on Unix.
// SO_REUSEADDR on Windows allows other sockets to take over a port in use,
// and does not distribute incoming connections among the sockets.
var (
	SO_REUSEPORT = Bool{Level: windows.SOL_SOCKET, Opt: windows.SO_REUSEADDR, Name: "SO_REUSEPORT"}
)

// SetFunc returns a [SetFunc] that sets the option to value.
func (opt Bool) SetFunc(value bool) SetFunc {
	v := 1
	if !value {
		v = 0
	}
	return func(fd uintptr) error {
		err := windows.SetsockoptInt(windows.Handle(fd), opt.Level, opt.Opt, v)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the option to value.
func (opt Int) SetFunc(value int) SetFunc {
	return func(fd uintptr) error {
		err := windows.SetsockoptInt(windows.Handle(fd), opt.Level, opt.Opt, value)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the linger option.
// A negative value disables linger. Otherwise, linger is enabled with value as the timeout in seconds.
// The value is truncated to 16 bits because the Windows linger structure uses u_short.
func (opt Linger) SetFunc(value int32) SetFunc {
	onoff := int32(1)
	if value < 0 {
		onoff = 0
	}
	l := &windows.Linger{Onoff: onoff, Linger: max(0, value)}
	return func(fd uintptr) error {
		err := windows.SetsockoptLinger(windows.Handle(fd), opt.Level, opt.Opt, l)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}
