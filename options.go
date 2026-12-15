package sockopts

import (
	"strconv"
)

// Option describes a socket option.
type Option struct {
	Level int    // Level is the protocol level. e.g. SOL_SOCKET
	Opt   int    // Opt is the option number. e.g. unix.SO_REUSEADDR
	Name  string // Name is the option name. It is used in error messages.
}

// Option types. Each type has a SetFunc method whose argument type matches the option value.
type (
	Bool    Option // Bool is an option that takes a boolean value.
	Int     Option // Int is an option that takes an int value.
	Byte    Option // Byte is an option that takes a byte value.
	String  Option // String is an option that takes a string value.
	Linger  Option // Linger is an option that takes a linger structure.
	Timeval Option // Timeval is an option that takes a timeval structure.
)

func levelString(level int) string {
	switch level {
	case SOL_SOCKET:
		return "SOL_SOCKET"
	case IPPROTO_IP:
		return "IPPROTO_IP"
	case IPPROTO_IPV6:
		return "IPPROTO_IPV6"
	case IPPROTO_TCP:
		return "IPPROTO_TCP"
	case IPPROTO_UDP:
		return "IPPROTO_UDP"
	default:
		return "level=" + "0x" + strconv.FormatInt(int64(level), 16)
	}
}
