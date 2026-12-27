// RuntimeCgoHandle: a program without C code imports runtime/cgo for Handle, which carries a Go value as a number.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/cgo"
	"sync"
	"unsafe"
)

type point struct{ x, y int }

type valuer interface{ Value() any }

type owner struct {
	cgo.Handle
	name string
}

// callback stands for a C function that holds a context pointer and passes it back.
func callback(context unsafe.Pointer) any {
	return (*(*cgo.Handle)(context)).Value()
}

func number(h uintptr) any { return cgo.Handle(h).Value() }

func attempt(name string, f func()) {
	defer func() { fmt.Println(name, "->", recover()) }()
	f()
}

func main() {
	p := &point{1, 2}
	h := cgo.NewHandle(p)
	fmt.Println(h != 0, h.Value() == any(p), number(uintptr(h)).(*point).y)

	h.Value().(*point).x = 7
	fmt.Println(*p, callback(unsafe.Pointer(&h)).(*point).x)

	for _, v := range []any{"text", 42, 1.5, []int{1, 2}, map[string]int{"a": 1}, errors.New("boom"), nil, point{3, 4}, [2]bool{true, false}} {
		h := cgo.NewHandle(v)
		fmt.Printf("%v %T\n", h.Value(), h.Value())
		h.Delete()
	}

	f := cgo.NewHandle(func(n int) int { return n * 2 })
	fmt.Println(f.Value().(func(int) int)(21))

	// Two handles of one value are two handles; deleting one leaves the other.
	a, b := cgo.NewHandle(p), cgo.NewHandle(p)
	fmt.Println(a == b, b-a, a.Value() == b.Value())
	a.Delete()
	fmt.Println(b.Value() == any(p))

	attempt("deleted value", func() { a.Value() })
	attempt("deleted twice", func() { a.Delete() })
	attempt("zero", func() { cgo.Handle(0).Value() })
	attempt("zero delete", func() { var z cgo.Handle; z.Delete() })

	o := owner{cgo.NewHandle("owned"), "o"}
	var v valuer = o
	value, bound := cgo.Handle.Value, o.Value
	fmt.Println(v.Value(), value(o.Handle), bound(), o.name)

	byHandle := map[cgo.Handle]string{b: "b", o.Handle: "o"}
	fmt.Println(byHandle[b], byHandle[o.Handle], len(byHandle))
	fmt.Printf("%T %d\n", h, unsafe.Sizeof(h)/unsafe.Sizeof(uintptr(0)))

	var wait sync.WaitGroup
	sums := make([]int, 8)

	for i := range sums {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for n := range 100 {
				h := cgo.NewHandle(n)
				runtime.Gosched()
				sums[i] += h.Value().(int)
				h.Delete()
			}
		}()
	}

	wait.Wait()
	fmt.Println(sums)
}
