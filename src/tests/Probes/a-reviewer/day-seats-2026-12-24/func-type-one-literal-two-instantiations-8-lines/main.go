// A func literal in generic code that captures nothing, and a generic function used as a value, instantiated with
// two array lengths (or two channel directions). In Go these are two func values of two types.
// ORDER=three instantiates over three first. No type switch.
package main

import (
	"fmt"
	"os"
	"reflect"
)

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func kind(x any) string {
	s := fmt.Sprintf("%T", x)
	if _, ok := x.(func([3]int) int); ok {
		s += " three"
	}
	if _, ok := x.(func([2]int) int); ok {
		s += " two"
	}
	if _, ok := x.(func(chan<- int) int); ok {
		s += " send"
	}
	if _, ok := x.(func(<-chan int) int); ok {
		s += " recv"
	}
	if _, ok := x.(func([4]int, [5]int) int); ok {
		s += " four,five"
	}
	if _, ok := x.(func([2]int, [3]int) int); ok {
		s += " two,three"
	}
	if _, ok := x.(func([4]int, [3]int) int); ok {
		s += " FOUR,THREE"
	}
	return s
}

func mk[T any]() func(T) int                { return func(T) int { return 1 } }
func mk2[T, U any]() func(T, U) int         { return func(T, U) int { return 2 } }
func size[T any](x T) int                   { return 3 }
func half[T any](f func(T, [3]int) int) any { return f }
func capt[T any](n int) func(T) int         { return func(T) int { return n } }

type S struct{}

func (S) Len2(a [2]int) int { return len(a) }
func (S) Len3(a [3]int) int { return len(a) }

func main() {
	threeFirst := os.Getenv("ORDER") == "three"
	show("1 a literal that captures nothing, two lengths", func() string {
		var a, b func([2]int) int
		var c func([3]int) int
		if threeFirst {
			c = mk[[3]int]()
			a = mk[[2]int]()
		} else {
			a = mk[[2]int]()
			c = mk[[3]int]()
		}
		b = mk[[2]int]()
		var held2 any = a
		var held3 any = c
		return kind(a) + " | " + kind(c) + " | " + kind(b) + " | held " + kind(held2) + " | " + kind(held3) + " | " + fmt.Sprint(reflect.TypeOf(a) == reflect.TypeOf(c), " ", reflect.TypeOf(a).In(0).Len(), " ", reflect.TypeOf(c).In(0).Len())
	})
	show("2 the same, called by reflect with an argument made from In(0)", func() string {
		f3 := mk[[3]int]()
		f2 := mk[[2]int]()
		t3, t2 := reflect.TypeOf(f3), reflect.TypeOf(f2)
		r3 := reflect.ValueOf(f3).Call([]reflect.Value{reflect.New(t3.In(0)).Elem()})
		r2 := reflect.ValueOf(f2).Call([]reflect.Value{reflect.New(t2.In(0)).Elem()})
		return fmt.Sprint(r3[0].Int(), " ", r2[0].Int(), " ", t3, " ", t2)
	})
	show("3 a generic function as a value, two lengths", func() string {
		var a func([2]int) int
		var c func([3]int) int
		if threeFirst {
			c = size[[3]int]
			a = size[[2]int]
		} else {
			a = size[[2]int]
			c = size[[3]int]
		}
		return kind(a) + " | " + kind(c)
	})
	show("4 a literal that captures nothing, two directions", func() string {
		var s func(chan<- int) int
		var r func(<-chan int) int
		if threeFirst {
			r = mk[<-chan int]()
			s = mk[chan<- int]()
		} else {
			s = mk[chan<- int]()
			r = mk[<-chan int]()
		}
		return kind(s) + " | " + kind(r)
	})
	show("5 control: a literal that captures something", func() string {
		a, c := capt[[2]int](1), capt[[3]int](1)
		if threeFirst {
			return kind(c) + " | " + kind(a)
		}
		return kind(a) + " | " + kind(c)
	})
	show("6 control: method values of one receiver", func() string {
		var s S
		return kind(s.Len2) + " | " + kind(s.Len3) + " | " + kind(S.Len2) + " | " + kind(S.Len3)
	})
	show("7 one place says half, another all, of two instantiations", func() string {
		a := mk2[[2]int, [3]int]()
		first := kind(half(a))
		b := mk2[[4]int, [5]int]()
		return first + " | " + kind(b) + " | " + kind(a) + " | " + fmt.Sprint(reflect.TypeOf(b))
	})
	show("8 in a map keyed by the type, and a slice of any", func() string {
		m := map[reflect.Type]int{}
		l := []any{mk[[2]int](), mk[[3]int](), mk[[4]int](), mk[[2]int]()}
		for _, x := range l {
			m[reflect.TypeOf(x)]++
		}
		return fmt.Sprint(len(m), " ", m[reflect.TypeOf(func([2]int) int { return 0 })], " ", m[reflect.TypeOf(func([3]int) int { return 0 })], " ", m[reflect.TypeOf(func([4]int) int { return 0 })]) + " | " + kind(l[0]) + " | " + kind(l[1])
	})
}
