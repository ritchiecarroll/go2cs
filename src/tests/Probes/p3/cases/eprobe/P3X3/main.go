package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"P3X3/lib"
)

type T struct{ n int }

func (t T) Get() int                 { return t.n }
func (t *T) Set(n int)               { t.n = n }
func (t T) Err() error               { return nil }
func (t T) Any() any                 { return t.n }
func (t T) Arr(a [3]int) [2]bool     { return [2]bool{} }
func (t T) Pair() (int, error)       { return t.n, nil }

type I interface{ Get() int }

type myErr struct{}

func (*myErr) Error() string { return "my" }

type named func() error
type handler func(string) int

func (h handler) Serve(s string) int { return h(s) }

type server interface{ Serve(string) int }

type holder struct {
	f func() error
	g func() any
}

func top() error                 { return nil }
func topAny() any                { return nil }
func topInt(x int) int           { return x }
func gen[E any](v E) E           { return v }
func variadic(a ...int) int      { return len(a) }
func multi() (int, error)        { return 0, nil }
func namedRes() (n int, err error) { return }
func mkf[E any]() func(E) E      { return func(v E) E { return v } }
func pass[E any](v E) any        { return v }
func param(f func() error) any   { return f }
func paramAny(f func() any) any  { return f }
func ret() func() any            { return func() any { return errors.New("x") } }
func retErr() func() error       { return func() error { return &myErr{} } }

func check[F any](label string, v any) {
	_, ok := v.(F)
	fmt.Println("check", label, ok)
}

func ea(label string, v any) {
	_, a := v.(func() error)
	_, b := v.(func() any)
	fmt.Println(label, a, b)
}

func sw(v any) string {
	switch v.(type) {
	case func() error:
		return "func() error"
	case func() any:
		return "func() any"
	case func() int:
		return "func() int"
	case func(int) int:
		return "func(int) int"
	case func(int):
		return "func(int)"
	case func(T) int:
		return "func(T) int"
	case func(*T, int):
		return "func(*T, int)"
	case func() (int, error):
		return "func() (int, error)"
	case func(string) int:
		return "func(string) int"
	case named:
		return "named"
	case handler:
		return "handler"
	case func():
		return "func()"
	case nil:
		return "nil"
	}
	return "other"
}

func main() {
	t := T{3}
	pt := &t
	var i I = t

	ea("top", top)
	ea("topAny", topAny)
	f := func() any { return errors.New("x") }
	ea("lit any returning error", f)
	var e error
	f2 := func() any { return e }
	ea("lit any returning error var", f2)
	f3 := func() error { return &myErr{} }
	ea("lit error returning ptr", f3)
	f4 := func() error { return nil }
	ea("lit error nil", f4)
	f5 := func() any { return nil }
	ea("lit any nil", f5)
	f6 := func() any { return 1 }
	ea("lit any int", f6)
	var direct any = func() any { return errors.New("x") }
	ea("direct", direct)
	ea("ret", ret())
	ea("retErr", retErr())
	ea("t.Err", t.Err)
	ea("t.Any", t.Any)
	ea("param", param(top))
	ea("param lit", param(func() error { return &myErr{} }))
	ea("paramAny lit", paramAny(func() any { return errors.New("x") }))
	ea("pass top", pass(top))
	ea("pass f", pass(f))
	ea("pass f3", pass(f3))
	ea("pass lit", pass(func() any { return errors.New("x") }))
	h := holder{f: top, g: f}
	ea("field f", h.f)
	ea("field g", h.g)
	ea("holder lit", holder{g: func() any { return e }}.g)
	m := map[string]func() any{"k": func() any { return e }}
	ea("map", m["k"])
	sl := []func() any{func() any { return e }, topAny}
	ea("slice0", sl[0])
	ea("slice1", sl[1])
	chf := make(chan func() any, 1)
	chf <- func() any { return e }
	ea("chan", <-chf)
	var arr [2]func() any
	arr[0] = func() any { return e }
	ea("array", arr[0])
	ea("lib.F", lib.F)
	ea("lib.Var", lib.Var)
	ea("lib.VarAny", lib.VarAny)
	ea("lib.Mk", lib.Mk())
	ea("lib.MkErr", lib.MkErr())
	ea("lib.Any", lib.Any())
	ea("lib.AnyLit", lib.AnyLit())
	a, b := lib.Is(f)
	fmt.Println("lib.Is f", a, b)
	a, b = lib.Is(top)
	fmt.Println("lib.Is top", a, b)
	ea("reflect top", reflect.ValueOf(top).Interface())
	ea("reflect f", reflect.ValueOf(f).Interface())
	ea("reflect Zero", reflect.Zero(reflect.TypeOf(top)).Interface())
	ea("reflect Method", reflect.ValueOf(t).MethodByName("Err").Interface())
	ea("reflect MakeFunc", reflect.MakeFunc(reflect.TypeOf(topAny), func([]reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.Zero(reflect.TypeOf((*any)(nil)).Elem())}
	}).Interface())
	var once = sync.OnceValue(func() error { return nil })
	ea("OnceValue", once)
	var nf func() error
	var fe func() error = named(top)
	ea("named to plain", fe)
	var n named = top
	ea("named", n)
	ea("lib.MkNamed", lib.MkNamed())
	defer func() {
		ea("deferred closure", f)
	}()

	check[func() int]("t.Get", t.Get)
	check[func() int]("pt.Get", pt.Get)
	check[func(int)]("pt.Set", pt.Set)
	check[func(int)]("t.Set", t.Set)
	check[func() int]("i.Get", i.Get)
	check[func(T) int]("T.Get", T.Get)
	check[func(*T) int]("(*T).Get", (*T).Get)
	check[func(*T, int)]("(*T).Set", (*T).Set)
	check[func(I) int]("I.Get", I.Get)
	check[func(T) error]("T.Err", T.Err)
	check[func(T) any]("T.Err as any", T.Err)
	check[func() (int, error)]("t.Pair", t.Pair)
	check[func() (int, error)]("multi", multi)
	check[func() (int, error)]("namedRes", namedRes)
	check[func(int) int]("gen[int]", gen[int])
	check[func(error) error]("gen[error]", gen[error])
	check[func(any) any]("gen[error] as any", gen[error])
	check[func(int) int]("mkf[int]", mkf[int]())
	check[func(any) any]("mkf[any]", mkf[any]())
	check[func(error) error]("mkf[error]", mkf[error]())
	check[func(any) any]("mkf[error] as any", mkf[error]())
	check[func(...int) int]("variadic", variadic)
	check[func([]int) int]("variadic as slice", variadic)
	check[func(string) string]("strings.ToUpper", strings.ToUpper)
	check[func(string) error]("errors.New", errors.New)
	check[func(string) any]("errors.New as any", errors.New)
	check[func(...any) string]("fmt.Sprint", fmt.Sprint)
	check[func([]byte, bool) (int, []byte, error)]("bufio.ScanLines", bufio.ScanLines)
	check[bufio.SplitFunc]("bufio.ScanLines as SplitFunc", bufio.ScanLines)
	var sf bufio.SplitFunc = bufio.ScanLines
	check[bufio.SplitFunc]("SplitFunc", sf)
	check[func([]byte, bool) (int, []byte, error)]("SplitFunc as plain", sf)
	var buf bytes.Buffer
	check[func(string) (int, error)]("buf.WriteString", buf.WriteString)
	check[func([]byte) (int, error)]("buf.Write", buf.Write)
	_, cancel := context.WithCancel(context.Background())
	check[context.CancelFunc]("cancel", cancel)
	check[func()]("cancel as plain", cancel)
	check[func()]("OnceFunc", sync.OnceFunc(func() {}))
	check[func() error]("nil func", nf)
	check[func() any]("nil func as any", nf)
	hd := handler(func(s string) int { return len(s) })
	check[handler]("handler", hd)
	check[func(string) int]("handler as plain", hd)
	check[server]("handler as server", hd)
	check[func(string) int]("hd.Serve", hd.Serve)
	check[any]("any", f)
	check[named]("named", n)
	check[func() error]("named as plain", n)
	check[func() any]("f generic", f)
	check[func() error]("f generic as error", f)
	check[func([3]int) [2]bool]("t.Arr", t.Arr)
	check[func(T, [3]int) [2]bool]("T.Arr", T.Arr)
	_, ok := any(t.Arr).(func([3]int) [2]bool)
	fmt.Println("t.Arr direct", ok)
	_, ok = any(T.Arr).(func(T, [3]int) [2]bool)
	fmt.Println("T.Arr direct", ok)
	arrLit := func(a [3]int) [2]bool { return [2]bool{} }
	_, ok = any(arrLit).(func([3]int) [2]bool)
	fmt.Println("arr lit", ok)
	_, ok = pass(arrLit).(func([3]int) [2]bool)
	fmt.Println("arr lit passed", ok)
	_, ok = reflect.ValueOf(arrLit).Interface().(func([3]int) [2]bool)
	fmt.Println("arr lit reflect", ok)

	for _, v := range []any{top, topAny, f, f3, t.Get, pt.Set, T.Get, (*T).Set, multi, t.Pair, topInt, gen[int], hd, hd.Serve, n, fe, cancel,
		lib.F, lib.Mk(), lib.MkNamed(), nil, nf, strings.ToUpper, i.Get, mkf[int]()} {
		fmt.Println(sw(v))
	}
}
