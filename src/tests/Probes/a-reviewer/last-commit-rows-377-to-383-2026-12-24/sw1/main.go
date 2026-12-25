// A switch whose tag is concrete and whose labels are interface values: each kind of tag, with labels that hold the same
// value, another value of the same type, a value of another type with the same bits, and nil.
package main

import (
	"errors"
	"fmt"
	"math"
)

type Value interface{ V() string }
type F float64
type I int
type S string
type P struct{ X, Y int }
type T struct{ N int }

func (f F) V() string  { return "F" }
func (i I) V() string  { return "I" }
func (s S) V() string  { return "S" }
func (p P) V() string  { return "P" }
func (t *T) V() string { return "T" }

type E struct{ msg string }

func (e *E) Error() string { return e.msg }

var calls int

func lab(v any) any { calls++; return v }

func swF(f F, a, b Value) string {
	switch f {
	case a:
		return "a"
	case b, F(7):
		return "b or 7"
	}
	return "none"
}

func swI(i I, a any, b Value) string {
	switch i {
	case a:
		return "a"
	case 3:
		return "three"
	case b:
		return "b"
	default:
		return "default"
	}
}

func swStr(s string, a any, b any) string {
	switch s {
	case a:
		return "a"
	case "lit":
		return "lit"
	case b:
		return "b"
	}
	return "none"
}

func swPtr(t *T, a Value, b any) string {
	switch t {
	case a:
		return "a"
	case b:
		return "b"
	case nil:
		return "nil"
	}
	return "none"
}

func swStruct(p P, a any, b Value) string {
	switch p {
	case a:
		return "a"
	case b:
		return "b"
	case P{9, 9}:
		return "nines"
	}
	return "none"
}

func swErr(e *E, a error, b any) string {
	switch e {
	case a:
		return "a"
	case b:
		return "b"
	}
	return "none"
}

func swFall(n int64, a, b any) (out string) {
	switch n {
	case a:
		out += "a "
		fallthrough
	case b:
		out += "b "
	case lab(int64(5)), lab(6):
		out += "call "
	default:
		out += "default "
	}
	return
}

func swChan(c chan int, a, b any) string {
	switch c {
	case a:
		return "a"
	case b:
		return "b"
	}
	return "none"
}

func swArr(x [2]S, a any) string {
	switch x {
	case a:
		return "a"
	case [2]S{"p", "q"}:
		return "pq"
	}
	return "none"
}

func swBool(ok bool, a any) string {
	switch ok {
	case a:
		return "a"
	case true:
		return "true"
	}
	return "false"
}

func main() {
	nan, negZero := F(math.NaN()), F(math.Copysign(0, -1))
	fmt.Println("01", swF(1.5, F(1.5), F(2)), swF(2, F(1.5), F(2)), swF(7, F(1), F(2)), swF(1, I(1), nil), swF(0, negZero, nil), swF(negZero, F(0), nil), swF(nan, nan, nil), swF(3, nil, nil))
	fmt.Println("02", swI(1, I(1), I(2)), swI(1, 1, I(2)), swI(1, int64(1), I(1)), swI(3, nil, nil), swI(4, F(4), nil), swI(5, nil, I(5)), swI(6, "6", S("6")))
	fmt.Println("03", swStr("x", "x", nil), swStr("x", S("x"), nil), swStr("lit", []byte("lit")[0], nil), swStr("e", errors.New("e"), nil), swStr("", nil, nil), swStr("b", 1, nil))
	t1, t2 := &T{1}, &T{1}
	var nilT *T
	var nilV Value
	fmt.Println("04", swPtr(t1, t1, t2), swPtr(t2, t1, t2), swPtr(t1, t2, nil), swPtr(nil, nil, nil), swPtr(nil, nilV, nilT), swPtr(nil, nilT, nil), swPtr(nilT, t1, (*E)(nil)), swPtr(t1, nil, any(t1)))
	fmt.Println("05", swStruct(P{1, 2}, P{1, 2}, nil), swStruct(P{1, 2}, P{2, 1}, P{1, 2}), swStruct(P{9, 9}, &P{9, 9}, nil), swStruct(P{}, struct{ X, Y int }{}, nil), swStruct(P{3, 3}, nil, nil))
	e1 := &E{"one"}
	var nilE *E
	var nilErr error
	fmt.Println("06", swErr(e1, e1, nil), swErr(e1, &E{"one"}, e1), swErr(nil, nilErr, nilE), swErr(nil, nilE, nil), swErr(e1, nilErr, nil), swErr(nilE, errors.New("x"), any(nilE)))
	fmt.Println("07", swFall(1, int64(1), nil), swFall(1, 1, int64(1)), swFall(5, nil, nil), swFall(6, nil, nil), swFall(9, int32(9), uint64(9)), calls)
	c1, c2 := make(chan int), make(chan int)
	var ro <-chan int = c1
	fmt.Println("08", swChan(c1, c1, c2), swChan(c2, c1, c2), swChan(c1, ro, nil), swChan(nil, nil, nil), swChan(nil, (chan int)(nil), nil), swChan(c1, nil, (chan int)(c1)))
	fmt.Println("09", swArr([2]S{"a", "b"}, [2]S{"a", "b"}), swArr([2]S{"p", "q"}, [2]string{"p", "q"}), swArr([2]S{}, nil), swBool(true, true), swBool(false, false), swBool(true, 1), swBool(false, nil))
	func() {
		defer func() { fmt.Println("10 recovered:", recover()) }()
		type U struct{ f func() }
		var u any = U{}
		switch x := (U{}); any(x) {
		case u:
			fmt.Println("10 equal")
		}
	}()
}
