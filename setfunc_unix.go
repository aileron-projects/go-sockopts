//go:build unix

package sockopts

import (
	"time"

	"golang.org/x/sys/unix"
)

// Protocol levels.
const (
	SOL_SOCKET   = unix.SOL_SOCKET
	IPPROTO_IP   = unix.IPPROTO_IP
	IPPROTO_IPV6 = unix.IPPROTO_IPV6
	IPPROTO_TCP  = unix.IPPROTO_TCP
	IPPROTO_UDP  = unix.IPPROTO_UDP
)

// SetFunc returns a [SetFunc] that sets the option to value.
func (opt Bool) SetFunc(value bool) SetFunc {
	v := 1
	if !value {
		v = 0
	}
	return func(fd uintptr) error {
		err := unix.SetsockoptInt(int(fd), opt.Level, opt.Opt, v)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the option to value.
func (opt Int) SetFunc(value int) SetFunc {
	return func(fd uintptr) error {
		err := unix.SetsockoptInt(int(fd), opt.Level, opt.Opt, value)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the option to value.
func (opt Byte) SetFunc(value byte) SetFunc {
	return func(fd uintptr) error {
		err := unix.SetsockoptByte(int(fd), opt.Level, opt.Opt, value)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the option to value.
func (opt String) SetFunc(value string) SetFunc {
	return func(fd uintptr) error {
		err := unix.SetsockoptString(int(fd), opt.Level, opt.Opt, value)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the linger option.
// A negative value disables linger. Otherwise, linger is enabled with value as the timeout.
//
// The unit of the timeout depends on the OS. It is seconds on Linux.
// On macOS, SO_LINGER is interpreted in ticks (1/100 second), so SetFunc(100) lingers for 1 second.
// To specify seconds on macOS, define a custom option with unix.SO_LINGER_SEC:
//
//	SO_LINGER_SEC := sockopts.Linger{Level: unix.SOL_SOCKET, Opt: unix.SO_LINGER_SEC, Name: "SO_LINGER_SEC"}
func (opt Linger) SetFunc(value int32) SetFunc {
	onoff := int32(1)
	if value < 0 {
		onoff = 0
	}
	l := &unix.Linger{Onoff: onoff, Linger: max(0, value)}
	return func(fd uintptr) error {
		err := unix.SetsockoptLinger(int(fd), opt.Level, opt.Opt, l)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}

// SetFunc returns a [SetFunc] that sets the timeout option, such as SO_SNDTIMEO and SO_RCVTIMEO, to value.
// Zero means no timeout. Negative values should not be used:
// macOS returns an error, while Linux treats them as zero.
// The value is truncated to microseconds, and the kernel may round it further
// (e.g. Linux rounds it up to the kernel tick).
//
// Note that sockets created by the [net] package are non-blocking,
// so these options do not affect Read and Write of [net.Conn].
// Use [net.Conn.SetDeadline] to set timeouts on them.
func (opt Timeval) SetFunc(value time.Duration) SetFunc {
	tv := unix.NsecToTimeval(value.Nanoseconds())
	return func(fd uintptr) error {
		err := unix.SetsockoptTimeval(int(fd), opt.Level, opt.Opt, &tv)
		if err != nil {
			return setError(err, levelString(opt.Level), opt.Name)
		}
		return nil
	}
}
