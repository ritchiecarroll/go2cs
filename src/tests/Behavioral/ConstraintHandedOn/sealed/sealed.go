// Package sealed hands exported constraints to unexported ones, and to some written in place.
package sealed

type Wide interface {
	Name() string
	Size() int
}
type closer interface {
	Close() error
	seal()
}
type Sealed interface {
	closer
	Name() string
}
type S struct{ N int }

func (S) Close() error   { return nil }
func (S) seal()          {}
func (s S) Name() string { return "s" }

func cl[T closer](t T) error                      { return t.Close() }
func All[T Sealed](t T) (string, error)           { return nm(t), cl(t) }
func nm[T interface{ Name() string }](t T) string { return t.Name() }

type named interface{ Name() string }

func un[T named](t T) string { return t.Name() }

type Pub interface {
	Name() string
	Close() error
}

func Un[T Pub](t T) string                        { return un(t) + nm(t) + in(t) + in2(t) }
func in[T interface{ Name() string }](t T) string { return nm(t) }
func in2[T interface {
	Name() string
	Close() error
}](t T) string {
	return t.Name()
}
