// Package lib declares interfaces with variadic methods and types that embed them.
package lib

type Logger interface {
	Logf(format string, args ...any)
	Emit(in string, out ...string) (int, string)
}

type Wide interface {
	Logger
	Errs(first error, rest ...error) []error
	Funcs(fs ...func() int) int
	Lists(lists ...[]int) int
	hidden(xs ...int) int
}

type Base struct {
	Logger
	ID int
}

type Wider struct{ Wide }

type Gen[T any] interface {
	Put(items ...T) []T
	Zero(items ...*T)
}

type Impl struct{ Prefix string }

func (i Impl) Errs(first error, rest ...error) []error { return append([]error{first}, rest...) }
func (i Impl) Funcs(fs ...func() int) (sum int) {
	for _, f := range fs {
		sum += f()
	}
	return
}
func (i Impl) Lists(lists ...[]int) (n int) {
	for _, list := range lists {
		n += len(list)
	}
	return
}
func (i Impl) hidden(xs ...int) int { return len(xs) }
func (i Impl) Logf(format string, args ...any) {
	println(i.Prefix, format, len(args))
}
func (i Impl) Emit(in string, out ...string) (int, string) { return len(out), in }

func Hidden(w Wide) int { return w.hidden(1, 2) + w.hidden() }
