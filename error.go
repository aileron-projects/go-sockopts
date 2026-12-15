package sockopts

// Error is the error returned when a socket option cannot be set.
type Error struct {
	Inner error  // Inner is the underlying error.
	Level string // Level is the protocol level. e.g. "SOL_SOCKET"
	Opt   string // Opt is the option name. e.g. "SO_BINDTOIFINDEX"
	Msg   string // Msg is the error message.
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error {
	return e.Inner
}

// Error returns the error message.
func (e *Error) Error() string {
	msg := "go-sockopts/sockopts: " + e.Level + ": " + e.Opt + ":"
	if e.Msg != "" {
		msg += " " + e.Msg
	}
	if e.Inner != nil {
		msg += " [" + e.Inner.Error() + "]"
	}
	return msg
}

// Is reports whether target is an [*Error] with the same Level and Opt.
func (e *Error) Is(target error) bool {
	ee, ok := target.(*Error)
	if ok {
		return e.Level == ee.Level && e.Opt == ee.Opt
	}
	return false
}

func setError(inner error, level, opt string) *Error {
	return &Error{
		Inner: inner,
		Level: level,
		Opt:   opt,
		Msg:   "failed to set socket option",
	}
}
