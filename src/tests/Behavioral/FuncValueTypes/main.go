// FuncValueTypes guards func values that cross into `any`, and the type Go gives them there. A method value with
// parameters converts straight to any, `any(t.M).(func(int))`. A variadic func keeps its own type, `func(...int) int`,
// as an argument too, where a type switch in the callee reads it. And a value receiver's variadic method value goes
// wherever a func value does: a return, an argument, a field, a map or a slice.
package main

import (
	"fmt"
	"reflect"
)

type T struct{ n int }

func (t T) M(x int)            { fmt.Println("M", t.n, x) }
func (t *T) P(x int) int       { t.n += x; return t.n }
func (t T) V(xs ...int) string { return fmt.Sprint(t.n, xs) }

type I interface{ M(int) }

func methodValues() {
	t := T{1}
	f := t.M
	g, ok := any(f).(func(int))
	fmt.Println(ok)
	g(1)
	any(t.M).(func(int))(2)
	h, ok := any(t.M).(func(int))
	fmt.Println(ok, h != nil)
	_, ok = any(t.M).(func(string))
	fmt.Println(ok)
	p := any(t.P).(func(int) int)
	fmt.Println(p(4), t.n)
	var i I = t
	any(i.M).(func(int))(3)
	any(T.M).(func(T, int))(t, 4)
	any((*T).P).(func(*T, int) int)(&t, 5)
	fmt.Println(t.n)
	switch m := any(t.M).(type) {
	case func(string):
		fmt.Println("string")
	case func(int):
		m(6)
	}
	v, ok := any(t.V).(func(...int) string)
	fmt.Println(ok)
	if ok {
		fmt.Println(v(1, 2))
	}
}

type Tail struct{ n int }

func (t Tail) V(xs ...int) string           { return fmt.Sprint(t.n, xs) }
func (t Tail) W(s string, xs ...any) string { return fmt.Sprint(t.n, s, len(xs)) }
func (t *Tail) P(xs ...int) int             { t.n += len(xs); return t.n }

func use(f func(...int) string) string { return f(7, 8, 9) }

type Slot struct{ f func(...int) string }

func give(t Tail) func(...int) string { return t.V }

func variadicMethodValues() {
	t := Tail{1}
	f := t.V
	fmt.Println(f(1, 2), f(), f([]int{3}...))
	var g func(...int) string = t.V
	t.n = 5
	fmt.Println(g(1), use(t.V), Slot{t.V}.f(4), give(t)(5, 6))
	w := t.W
	fmt.Println(w("a", 1, "b"), w("c"))
	p := t.P
	fmt.Println(p(1, 2), t.n)
	g = t.V
	fmt.Println(g(1, 1))
	m := map[string]func(...int) string{"v": t.V}
	fmt.Println(m["v"](2))
	fs := []func(...int) string{t.V, Tail{9}.V}
	fmt.Println(fs[0](), fs[1](1))
}

func sum(xs ...int) int            { return len(xs) }
func lead(s string, xs ...int) int { return len(s) + len(xs) }
func sliced(xs []int) int          { return len(xs) }
func act(xs ...string)             { fmt.Println("act", len(xs)) }

type Fn func(...int) int

type box struct{ f any }

func kind(v any) string {
	switch v.(type) {
	case func([]int) int:
		return "slice"
	case func(...int) int:
		return "variadic"
	case func(string, ...int) int:
		return "lead"
	case func(...any) string:
		return "sprint"
	}
	return "none"
}

type holder struct{ n int }

func (h holder) join(xs ...int) int { return h.n + len(xs) }

func every(vs ...any) {
	for _, v := range vs {
		fmt.Print(kind(v), " ")
	}
	fmt.Println()
}

func routes() any {
	h := holder{2}
	every(sum, lead, fmt.Sprint, h.join, func(xs ...int) int { return 0 }, Fn(sum))
	all := append([]any{sum}, sum, h.join, sliced)
	every(all...)
	m := map[string]any{"a": sum}
	m["b"] = h.join
	every(m["a"], m["b"])
	c := make(chan any, 1)
	c <- sum
	every(<-c)
	defer every(sum, h.join)
	defer func(v any) { fmt.Println("deferred", kind(v)) }(sum)
	var v any = h.join
	every(v)
	return sum
}

func variadicTypes() {
	every(routes())
	_, ok := any(fmt.Sprint).(func(...any) string)
	fmt.Println("lib", ok)
	_, ok = any(fmt.Sprint).(func([]any) string)
	fmt.Println("lib slice", ok)
	_, ok = any(sum).(func(...int) int)
	fmt.Println("own", ok)
	_, ok = any(sum).(func([]int) int)
	fmt.Println("own slice", ok)
	_, ok = any(sliced).(func(...int) int)
	fmt.Println("sliced as variadic", ok)
	_, ok = any(sliced).(func([]int) int)
	fmt.Println("sliced", ok)
	_, ok = any(lead).(func(string, ...int) int)
	fmt.Println("lead", ok)
	_, ok = any(act).(func(...string))
	fmt.Println("act", ok)
	f := sum
	_, ok = any(f).(func(...int) int)
	fmt.Println("var", ok)
	lit := func(xs ...int) int { return len(xs) }
	_, ok = any(lit).(func(...int) int)
	fmt.Println("lit", ok)
	var a any = sum
	if g, ok := a.(func(...int) int); ok {
		fmt.Println("call", g(1, 2, 3), g([]int{4}...), g())
	}
	_, ok = any(Fn(sum)).(Fn)
	fmt.Println("defined", ok)
	_, ok = any(Fn(sum)).(func(...int) int)
	fmt.Println("defined as plain", ok)
	_, ok = box{sum}.f.(func(...int) int)
	fmt.Println("field", ok)
	fmt.Println(kind(sum), kind(sliced), kind(lead), kind(fmt.Sprint), kind(f), kind(lit))
	fmt.Printf("%T %T %T %T %T %T\n", sum, sliced, lead, fmt.Sprint, f, lit)
	fmt.Println(reflect.TypeOf(sum), reflect.TypeOf(sum).IsVariadic(), reflect.TypeOf(sliced).IsVariadic(), reflect.TypeOf(fmt.Sprint).IsVariadic())
	fmt.Println(reflect.TypeOf(sum) == reflect.TypeOf(sliced), reflect.TypeOf(sum) == reflect.TypeOf(lit))
	defer func() { fmt.Println(recover()) }()
	_ = any(sum).(func([]int) int)
}

func main() {
	methodValues()
	variadicMethodValues()
	variadicTypes()
}
