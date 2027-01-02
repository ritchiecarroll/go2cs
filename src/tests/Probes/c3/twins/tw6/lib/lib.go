package lib

import (
	"fmt"
	"iter"
	"runtime"
	"time"
)

func Seq(n int, d time.Duration) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			time.Sleep(d)
			if !yield(i) {
				return
			}
		}
	}
}

type T struct {
	N int
	D time.Duration
}

func (t *T) All() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i := range t.N {
			time.Sleep(t.D)
			if !yield(i, fmt.Sprint("v", i)) {
				return
			}
		}
	}
}

// Logger has a variadic method that finds its caller.
type Logger interface {
	Printf(format string, args ...any) int
}
type slow struct{ d time.Duration }

func name(skip int) string {
	pc, _, _, _ := runtime.Caller(skip)
	return runtime.FuncForPC(pc).Name()
}
func (s *slow) Printf(format string, args ...any) int {
	n := len(name(1)) + len(fmt.Sprintf(format, args...))
	time.Sleep(s.d)
	return n
}
func New(d time.Duration) Logger { return &slow{d} }
