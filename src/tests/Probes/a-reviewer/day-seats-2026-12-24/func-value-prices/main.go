// The price of func values in interfaces and in reflect: an ordinary func type (no array, no one-way channel) and,
// beside it, one with an array and one with a one-way channel. Nanoseconds a step; PF_N sets the loop.
package main

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"time"
)

var sink any
var total int

type holder struct {
	Plain func(int) int
	Arr   func([2]int) int
	Dir   func(<-chan int) int
	Nil   func(int) int
}

func timed(label string, n int, f func(n int)) {
	f(n / 10)
	t := time.Now()
	f(n)
	fmt.Printf("%s: %.1f\n", label, float64(time.Since(t).Nanoseconds())/float64(n))
}

func kindOf(x any) int {
	switch x.(type) {
	case func(string):
		return 1
	case func():
		return 2
	case func(int) int:
		return 3
	case func([3]int) int:
		return 4
	case func([2]int) int:
		return 5
	case func(chan<- int) int:
		return 6
	case func(<-chan int) int:
		return 7
	}
	return 0
}

func main() {
	n := 2000000
	if v, err := strconv.Atoi(os.Getenv("PF_N")); err == nil {
		n = v
	}
	plain := func(i int) int { return i + 1 }
	arr := func(a [2]int) int { return a[0] }
	dir := func(c <-chan int) int { return cap(c) }
	h := &holder{Plain: plain, Arr: arr, Dir: dir}
	sl := []func(int) int{plain, nil}
	sa := []func([2]int) int{arr, nil}
	var px, ax, dx, nx any = h.Plain, h.Arr, h.Dir, h.Nil

	timed("ordinary: a local to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = plain
		}
	})
	timed("ordinary: a struct field to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = h.Plain
		}
	})
	timed("ordinary: a slice element to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = sl[i&1]
		}
	})
	timed("ordinary: a nil struct field to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = h.Nil
		}
	})
	timed("ordinary: type switch", n, func(n int) {
		for i := 0; i < n; i++ {
			total += kindOf(px)
		}
	})
	timed("ordinary: type switch of a nil func", n, func(n int) {
		for i := 0; i < n; i++ {
			total += kindOf(nx)
		}
	})
	timed("ordinary: assertion and call", n, func(n int) {
		for i := 0; i < n; i++ {
			if f, ok := px.(func(int) int); ok {
				total += f(i)
			}
		}
	})
	timed("ordinary: reflect.TypeOf", n, func(n int) {
		for i := 0; i < n; i++ {
			if reflect.TypeOf(px).NumIn() == 1 {
				total++
			}
		}
	})
	timed("ordinary: reflect Field and Interface", n/4, func(n int) {
		v := reflect.ValueOf(h).Elem()
		for i := 0; i < n; i++ {
			sink = v.Field(0).Interface()
		}
	})
	timed("ordinary: reflect Call", n/20, func(n int) {
		v := reflect.ValueOf(plain)
		args := []reflect.Value{reflect.ValueOf(1)}
		for i := 0; i < n; i++ {
			total += int(v.Call(args)[0].Int())
		}
	})
	timed("ordinary: reflect Method Call on a struct of funcs' pointer, Field(0).Call", n/20, func(n int) {
		v := reflect.ValueOf(h).Elem()
		args := []reflect.Value{reflect.ValueOf(1)}
		for i := 0; i < n; i++ {
			total += int(v.Field(0).Call(args)[0].Int())
		}
	})
	timed("ordinary: Sprintf %T", n/20, func(n int) {
		for i := 0; i < n; i++ {
			total += len(fmt.Sprintf("%T", px))
		}
	})
	timed("array: a local to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = arr
		}
	})
	timed("array: a struct field to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = h.Arr
		}
	})
	timed("array: a slice element to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = sa[i&1]
		}
	})
	timed("array: type switch", n, func(n int) {
		for i := 0; i < n; i++ {
			total += kindOf(ax)
		}
	})
	timed("array: assertion and call", n, func(n int) {
		for i := 0; i < n; i++ {
			if f, ok := ax.(func([2]int) int); ok {
				total += f([2]int{i, 0})
			}
		}
	})
	timed("array: reflect Field and Interface", n/4, func(n int) {
		v := reflect.ValueOf(h).Elem()
		for i := 0; i < n; i++ {
			sink = v.Field(1).Interface()
		}
	})
	timed("one-way channel: a struct field to any", n, func(n int) {
		for i := 0; i < n; i++ {
			sink = h.Dir
		}
	})
	timed("one-way channel: type switch", n, func(n int) {
		for i := 0; i < n; i++ {
			total += kindOf(dx)
		}
	})
	fmt.Println("total", total != 0)
}
