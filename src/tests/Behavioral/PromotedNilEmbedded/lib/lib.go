package lib

// Logger's methods accept a nil *Logger, some by checking and some by never reading it.
type Logger struct{ prefix string }

func (l *Logger) Enabled() bool                   { return false }
func (l *Logger) Log(msg string, args ...any) int { return len(msg) + len(args) }
func (l *Logger) Prefix() string {
	if l == nil {
		return "none"
	}
	return l.prefix
}
func (l *Logger) MustPrefix() string { return l.prefix }
func (l Logger) Copy() string        { return "copy" }

type Base struct{ Logger }
type Wrap struct{ *Logger }
