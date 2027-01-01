package lib

import "fmt"

// V has the methods that a generic interface asks for.
type V struct{ N int }

func (s V) arg(c ...int) string { return fmt.Sprint("V.arg ", s.N, c) }

func (s V) one(c int) string { return fmt.Sprint("V.one ", s.N, c) }

type args[T any] interface{ arg(...T) string }

type ones[T any] interface{ one(T) string }

func Try[T any](v any, t T) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r += fmt.Sprint(" panic ", e)
		}
	}()
	if x, ok := v.(ones[T]); ok {
		r += x.one(t)
	}
	x, ok := v.(args[T])
	r += fmt.Sprint(" ", ok, " ")
	if ok {
		r += x.arg(t, t)
	}
	if x, ok := v.(interface{ arg(...T) string }); ok {
		r += " lit " + x.arg(t)
	}
	return
}
