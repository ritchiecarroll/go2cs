// A type switch case and an assertion that name an alias of an unnamed interface.
package main

import (
	"errors"
	"fmt"

	"ai3/lib"
	"ai3/mid"
)

type Messager = interface{ Message() string }
type M2 = Messager
type M3 = M2
type FarMessager = mid.Messager
type FarCoded = mid.Coded
type Failer = interface{ Error() string }
type Anything = interface{}
type Any2 = Anything
type Both = interface {
	Messager
	fmt.Stringer
}
type Wide = interface {
	Message() string
	Code() int
	Extra()
}

type msg struct{ s string }

func (m msg) Message() string { return "msg " + m.s }

type pmsg struct{ s string }

func (m *pmsg) Message() string { return "pmsg " + m.s }

type coded struct{ n int }

func (c coded) Message() string { return "coded" }
func (c coded) Code() int       { return c.n }

type both struct{}

func (both) Message() string { return "both" }
func (both) String() string  { return "both!" }

type wrap struct {
	msg
	n int
}

type intGet int

func (i intGet) Get() int { return int(i) }

type strGet string

func (s strGet) Get() string { return string(s) }

type str string

func (s str) String() string { return string(s) }

func values() []any {
	var np *pmsg
	var nilM Messager
	return []any{msg{"a"}, &msg{"b"}, pmsg{"c"}, &pmsg{"d"}, coded{7}, both{}, wrap{msg{"w"}, 1}, intGet(3), strGet("g"), str("s"), lib.Note("n"), 42, "text", nil, np, nilM, errors.New("e")}
}

func each(f func(v any) string) string {
	r := ""
	for _, v := range values() {
		r += f(v) + ";"
	}
	return r
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func u0001() string {
	return each(func(v any) string {
		switch x := v.(type) {
		case Messager:
			return "M:" + func() (s string) { defer func() { recover(); s += "" }(); return x.Message() }()
		case nil:
			return "nil"
		default:
			return "-"
		}
	})
}

func u0002() string {
	return each(func(v any) string {
		r := ""
		switch v.(type) {
		case M2:
			r += "2"
		}
		switch v.(type) {
		case M3:
			r += "3"
		}
		switch v.(type) {
		case lib.Messager:
			r += "L"
		}
		switch v.(type) {
		case mid.Messager:
			r += "m"
		}
		switch v.(type) {
		case FarMessager:
			r += "F"
		}
		return r
	})
}

func u0003() string {
	return each(func(v any) string {
		switch v.(type) {
		case Wide:
			return "wide"
		case FarCoded:
			return "coded"
		case Both:
			return "both"
		case Messager:
			return "msg"
		case Failer:
			return "fail"
		}
		return "-"
	})
}

func u0004() string {
	return each(func(v any) string {
		switch x := v.(type) {
		case fmt.Stringer, Messager:
			return fmt.Sprintf("either %T", x)
		case int, Failer:
			return fmt.Sprintf("int-or-fail %T", x)
		}
		return "-"
	})
}

func u0005() string {
	return each(func(v any) string {
		r := ""
		switch v.(type) {
		case Anything:
			r += "A"
		default:
			r += "d"
		}
		switch v.(type) {
		case nil:
			r += "n"
		case Any2:
			r += "2"
		}
		switch v.(type) {
		case Messager:
			r += "M"
		case any:
			r += "a"
		default:
			r += "x"
		}
		return r
	})
}

func u0006() string {
	return each(func(v any) string {
		switch x := v.(type) {
		case Both:
			return fmt.Sprintf("both %T", x)
		case Wide:
			return "wide"
		}
		return "-"
	})
}

func u0007() string {
	return each(func(v any) string {
		_, a := v.(Messager)
		_, b := v.(M3)
		_, c := v.(FarMessager)
		_, d := v.(FarCoded)
		_, e := v.(Wide)
		_, f := v.(Anything)
		_, g := v.(Both)
		_, h := v.(lib.Anything)
		return fmt.Sprint(a, b, c, d, e, f, g, h)[0:0] + bits(a, b, c, d, e, f, g, h)
	})
}

func bits(bs ...bool) string {
	r := ""
	for _, b := range bs {
		if b {
			r += "1"
		} else {
			r += "0"
		}
	}
	return r
}

func u0008() string {
	var v any = msg{"x"}
	m := v.(Messager)
	r := m.Message() + "|" + v.(M3).Message() + "|" + v.(FarMessager).Message()
	func() {
		defer func() { r += fmt.Sprint("|", recover()) }()
		_ = any(42).(Messager)
	}()
	func() {
		defer func() { r += fmt.Sprint("|", recover()) }()
		_ = any(msg{"y"}).(FarCoded)
	}()
	func() {
		defer func() { r += fmt.Sprint("|", recover()) }()
		var n any
		_ = n.(M2)
	}()
	return r
}

func u0009() string {
	var m Messager = msg{"p"}
	var far FarMessager = coded{1}
	var a any = &m
	var b any = &far
	var c any = (*Messager)(nil)
	r := ""
	for _, v := range []any{a, b, c, m, &msg{"q"}, 1} {
		switch x := v.(type) {
		case *Messager:
			if x == nil {
				r += "nilptr;"
			} else {
				r += "ptr " + (*x).Message() + ";"
			}
		case *lib.Coded:
			r += "codedptr;"
		case Messager:
			r += "val " + x.Message() + ";"
		default:
			r += "-;"
		}
	}
	p, ok := a.(*M3)
	_, ok2 := a.(*FarCoded)
	return r + fmt.Sprint(ok, ok2, (*p).Message(), fmt.Sprintf(" %T", a))
}

func u0010() string {
	type Local = interface{ Message() string }
	type LocalCode = interface{ Code() int }
	return each(func(v any) string {
		switch v.(type) {
		case interface{ Get() string }:
			return "gets"
		case LocalCode:
			return "code"
		case Local:
			return "local"
		}
		return "-"
	})
}

func u0011() string {
	var s fmt.Stringer = both{}
	var e error = errors.New("e")
	var m Messager = coded{2}
	r := ""
	switch x := s.(type) {
	case Messager:
		r += "s:" + x.Message()
	}
	switch e.(type) {
	case Messager:
		r += " e:msg"
	case Failer:
		r += " e:fail"
	}
	switch x := m.(type) {
	case FarCoded:
		r += fmt.Sprint(" m:coded", x.Code())
	case M3:
		r += " m:msg"
	}
	_, ok := s.(Both)
	_, ok2 := e.(Failer)
	return r + fmt.Sprint(" ", ok, ok2)
}

func isA[T any](v any) bool {
	_, ok := v.(T)
	return ok
}

func caseOf[T any](v any) string {
	switch v.(type) {
	case T:
		return "T"
	}
	return "-"
}

func u0012() string {
	return each(func(v any) string {
		return bits(isA[Messager](v), isA[FarCoded](v), isA[Wide](v), isA[Anything](v)) + caseOf[M3](v) + caseOf[lib.Coded](v)
	})
}

func u0013() string {
	return each(lib.Describe) + lib.Describe(lib.Note("z"))
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
	show(13, u0013)
}
