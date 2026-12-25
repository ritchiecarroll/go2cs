// Package c18: three levels, generic structs between, and a variadic method.
package c18

import "fmt"

type logger interface {
	Logf(format string, args ...any) string
	Close() error
}

type std struct{}

func (std) Logf(format string, args ...any) string { return fmt.Sprintf(format, args...) }
func (std) Close() error                           { return nil }

type base[T any] struct {
	logger
	v T
}

type mid struct {
	*base[int]
	name string
}

type S struct{ mid }

type T struct{ *mid }

func (t *T) Close() error { return fmt.Errorf("%s closed", t.name) }

func Run() string {
	m := mid{&base[int]{std{}, 4}, "m"}
	s := S{m}
	t := &T{&m}
	var a, b logger = s, t
	return a.Logf("%d-%s", s.v, s.name) + fmt.Sprint(a.Close()) + b.Logf("%v", t.v) + fmt.Sprint(b.Close()) + t.Logf("x")
}
