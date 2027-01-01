// Package front is logr's shape: a front end that calls a sink it does not know.
package front

type Sink interface{ Info(msg string) string }

func Plain(s Sink, msg string) string { r := s.Info(msg); return r }

func Loop(sinks []Sink, msg string) string {
	r := ""
	for _, s := range sinks {
		r = s.Info(msg)
	}
	return r
}

func Switch(s Sink, level int, msg string) string {
	switch level {
	case 0:
		return s.Info(msg)
	}
	return ""
}

func Deferred(s Sink, msg string) (r string) {
	defer func() { r += "" }()
	r = s.Info(msg)
	return r
}

// Each calls a function it is given, in a loop: its own frame is in the stack of what f calls (P3).
func Each(n int, f func(i int)) {
	for i := 0; i < n; i++ {
		f(i)
	}
}
