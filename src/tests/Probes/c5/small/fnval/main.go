package main

import (
	"fmt"
	"reflect"
)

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

func main() {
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
