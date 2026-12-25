package main

import (
	"errors"
	"unsafe"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
)

type pt struct{ X, Y int }

type named int

type strg struct{ s string }

func (s strg) String() string { return "stringer:" + s.s }

type errT struct{ code int }

func (e errT) Error() string { return fmt.Sprintf("errT %d", e.code) }

type fl float64

type fn func()

type impl struct{ n int }

func (impl) M() {}

type mer interface{ M() }

func main() {
	kind := os.Args[1]
	switch kind {
	case "string":
		panic("boom")
	case "int":
		panic(42)
	case "named":
		panic(named(7))
	case "float":
		panic(1.5)
	case "namedfloat":
		panic(fl(2.25))
	case "bool":
		panic(true)
	case "complex":
		panic(complex(1, 2))
	case "uint8":
		panic(uint8(200))
	case "rune":
		panic('x')
	case "struct":
		panic(pt{1, 2})
	case "ptr":
		panic(&pt{1, 2})
	case "slice":
		panic([]int{1, 2})
	case "map":
		panic(map[string]int{"a": 1})
	case "error":
		panic(errors.New("an error"))
	case "errT":
		panic(errT{3})
	case "stringer":
		panic(strg{"s"})
	case "fmterr":
		panic(fmt.Errorf("wrapped: %w", errT{4}))
	case "nil":
		panic(nil)
	case "repanic":
		defer func() {
			r := recover()
			panic(fmt.Sprint("again: ", r))
		}()
		panic("first")
	case "nested":
		defer func() { panic("second") }()
		panic("first")
	case "goroutine":
		var wg sync.WaitGroup
		wg.Add(1)
		go func() { defer wg.Done(); panic("in goroutine") }()
		wg.Wait()
	case "index":
		s := []int{1}
		i := 5
		_ = s[i]
	case "nilmap":
		var m map[string]int
		m["a"] = 1
	case "divzero":
		z := 0
		fmt.Println(1 / z)
	case "assert":
		var a any = "s"
		_ = a.(int)
	case "closed":
		c := make(chan int)
		close(c)
		close(c)
	case "deadlock":
		c := make(chan int)
		<-c
	case "exit3":
		defer fmt.Println("deferred does not run")
		os.Exit(3)
	case "goexit":
		go func() {}()
		runtime.Goexit()
	case "stack":
		buf := make([]byte, 1<<16)
		n := runtime.Stack(buf, false)
		st := string(buf[:n])
		fmt.Println(strings.HasPrefix(st, "goroutine "), strings.Contains(st, "main.main"), strings.Contains(st, "[running]"))
		ds := string(debug.Stack())
		fmt.Println(strings.Contains(ds, "main.main"), strings.Contains(ds, "runtime/debug.Stack"))
		debug.PrintStack()
	case "anon":
		panic(struct{ A int }{1})
	case "iface":
		var m mer = impl{1}
		panic(m)
	case "func":
		panic(func() {})
	case "namedfn":
		panic(fn(func() {}))
	case "unsafeptr":
		x := 1
		panic(unsafe.Pointer(&x))
	case "nilptr":
		var p *pt
		panic(p)
	case "nilmapv":
		var m map[string]int
		panic(m)
	case "concmap":
		m := map[int]int{}
		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func(g int) {
				defer wg.Done()
				for i := 0; i < 1000000; i++ {
					m[i%1000+g] = i
				}
			}(g)
		}
		wg.Wait()
		fmt.Println("no fatal")
	}
}
