// Package lib holds sealed interfaces and the types that meet them.
package lib

import "fmt"

type Sized interface {
	Name() string
	size() int
}

type Named interface {
	Name() string
	tag() string
}

type Failure interface {
	error
	code() int
}

type V struct{ N int }

func (v V) Name() string { return fmt.Sprint("v", v.N) }
func (v V) size() int    { return v.N }
func (v V) tag() string  { return "t" + v.Name() }

type E struct{ C int }

func (e *E) Error() string { return fmt.Sprint("failure ", e.C) }
func (e *E) code() int     { return e.C }

func SizeOf(s Sized) int { return s.size() }
func Code(f Failure) int { return f.code() }

func AsNamed(s Sized) string {
	if n, ok := s.(Named); ok {
		return n.tag()
	}
	return "not named"
}

func Total[T Sized](items ...T) int {
	sum := 0
	for _, item := range items {
		sum += item.size()
	}
	return sum
}

func Describe(value any) string {
	switch v := value.(type) {
	case Failure:
		return fmt.Sprint("failure:", v.code())
	case Named:
		return "named:" + v.tag()
	case Sized:
		return fmt.Sprint("sized:", v.size())
	case fmt.Stringer:
		return "stringer:" + v.String()
	}
	return "other"
}
