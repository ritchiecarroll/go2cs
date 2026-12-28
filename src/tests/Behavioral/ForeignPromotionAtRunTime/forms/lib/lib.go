package lib

import (
	"fmt"
	"reflect"
)

type T struct{ N int }

func (t T) m() string             { return fmt.Sprint("lib.T.m ", t.N) }
func (t *T) p(d int) (int, error) { t.N += d; return t.N, nil }
func (t T) Shown() string         { return fmt.Sprint("shown ", t.N) }

type Q struct{ N int }

func (q Q) m() string { return fmt.Sprint("lib.Q.m ", q.N) }

type Own struct{ T }

func (o Own) m() string { return "lib.Own.m over " + o.T.m() }

type inner struct{ T }
type Hid struct{ inner }

func NewHid(n int) Hid { return Hid{inner{T{n}}} }

type Un struct{}

func (Un) testEmbeddedByValue() {}

type hasM interface{ m() string }
type hasP interface{ p(int) (int, error) }
type both interface {
	m() string
	p(int) (int, error)
	Shown() string
}
type gen[X any] interface {
	m() X
}
type Exp interface{ m() string }

func Name(v any) string {
	if x, ok := v.(hasM); ok {
		return x.m()
	}
	return "no"
}
func Ptr(v any) string {
	if x, ok := v.(hasP); ok {
		a, err := x.p(10)
		b, _ := x.p(1)
		return fmt.Sprint(a, b, err)
	}
	return "no"
}
func Both(v any) string {
	if x, ok := v.(both); ok {
		n, _ := x.p(1)
		return fmt.Sprint(x.m(), n, x.Shown())
	}
	return "no"
}
func Gen(v any) string {
	_, i := v.(gen[int])
	x, s := v.(gen[string])
	if s {
		return x.m()
	}
	return fmt.Sprint("no ", i, s)
}
func Lit(v any) string {
	if x, ok := v.(interface{ m() string }); ok {
		return x.m()
	}
	return "no"
}
func Switch(v any) string {
	switch x := v.(type) {
	case hasP:
		return "p"
	case hasM:
		return "m " + x.m()
	}
	return "none"
}
func Register(srv any) string {
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
		return "checked"
	}
	return "unchecked"
}
func ExpOf(v any) string {
	if x, ok := v.(Exp); ok {
		return x.m()
	}
	return "no"
}

func Impl(v any) string {
	t := reflect.TypeOf(v)
	return fmt.Sprint(t.Implements(reflect.TypeFor[hasM]()), t.Implements(reflect.TypeFor[hasP]()), t.Implements(reflect.TypeFor[both]()), t.ConvertibleTo(reflect.TypeFor[hasM]()))
}

func Set(v any) (r string) {
	defer func() {
		if recover() != nil {
			r = "refused"
		}
	}()
	var x hasM
	reflect.ValueOf(&x).Elem().Set(reflect.ValueOf(v))
	return x.m()
}

func Must(v any) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = fmt.Sprint(e)
		}
	}()
	return v.(hasM).m()
}
