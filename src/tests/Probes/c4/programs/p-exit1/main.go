package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
)

type St int

func (s St) String() string { return "St" }

type Er struct{ a int }

func (e Er) Error() string { return "Er!" }

type PE struct{ a int }

func (e *PE) Error() string { return "PE!" }

type S struct {
	a int
	b string
}
type My string
type MyI int
type MyF float64
type BadE struct{}

func (BadE) Error() string { panic("in error") }

func rec(n int) int {
	if n == 0 {
		return 0
	}
	return rec(n-1) + 1
}

func main() {
	defer fmt.Println("main deferred")
	fmt.Println("start")
	switch os.Args[1] {
	case "str":
		panic("a string")
	case "strnl":
		panic("a\nb")
	case "int":
		panic(42)
	case "float":
		panic(1.5)
	case "err":
		panic(errors.New("an err"))
	case "er":
		panic(Er{1})
	case "pe":
		panic(&PE{1})
	case "stringer":
		panic(St(3))
	case "struct":
		panic(S{1, "x"})
	case "my":
		panic(My("m"))
	case "myi":
		panic(MyI(4))
	case "myf":
		panic(MyF(4.5))
	case "bool":
		panic(true)
	case "rune":
		panic('x')
	case "cplx":
		panic(1 + 2i)
	case "slice":
		var x any = "p"
		_ = x
		panic(errors.Join(errors.New("a"), errors.New("b")))
	case "bade":
		panic(BadE{})
	case "nil":
		panic(nil)
	case "wrap":
		panic(fmt.Errorf("w: %w", os.ErrNotExist))
	case "sprintf":
		panic(fmt.Sprintf("x=%d", 5))
	case "exit3":
		os.Exit(3)
	case "exit0":
		os.Exit(0)
	case "exit256":
		os.Exit(256)
	case "exit-1":
		os.Exit(-1)
	case "fatal":
		log.SetFlags(0)
		log.Fatal("fatal msg")
	case "logpanic":
		log.SetFlags(0)
		log.Panicf("lp %d", 1)
	case "idx":
		a := []int{1}
		i := 5
		fmt.Println(a[i])
	case "nilptr":
		var p *S
		fmt.Println(p.b)
	case "nilmap":
		var m map[string]int
		m["a"] = 1
	case "div":
		z := 0
		fmt.Println(1 / z)
	case "assert":
		var x any = "s"
		fmt.Println(x.(int))
	case "deadlock":
		<-make(chan int)
	case "deadlock-sel":
		select {}
	case "deadlock-mu":
		var m sync.Mutex
		m.Lock()
		m.Lock()
	case "deadlock-wg":
		var wg sync.WaitGroup
		wg.Add(1)
		wg.Wait()
	case "deadlock-nil":
		var c chan int
		c <- 1
	case "unlock":
		var m sync.Mutex
		defer func() { fmt.Println("rec", recover()) }()
		m.Unlock()
	case "runlock":
		var m sync.RWMutex
		m.RUnlock()
	case "gopanic":
		done := make(chan int)
		go func() {
			defer fmt.Println("g deferred")
			panic("in goroutine")
		}()
		<-done
	case "goexit-main":
		runtime.Goexit()
	case "goexit-main-other":
		go func() { fmt.Println("other"); os.Exit(7) }()
		runtime.Goexit()
	case "repanic":
		defer func() {
			r := recover()
			fmt.Println("r", r)
			panic(fmt.Sprint("again ", r))
		}()
		panic("first")
	case "repanic-same":
		defer func() {
			r := recover()
			panic(r)
		}()
		panic("first")
	case "defer-panic":
		defer func() { panic("second") }()
		panic("first")
	case "recovered":
		func() {
			defer func() { recover() }()
			panic("x")
		}()
		fmt.Println("fine")
	case "defer-exit":
		defer os.Exit(4)
		panic("x")
	case "exit-in-goroutine":
		go os.Exit(5)
		select {}
	case "main-returns":
		go func() {
			for {
			}
		}()
	case "overflow-stack":
		var f func(int) int
		f = func(i int) int { return f(i+1) + 1 }
		fmt.Println(f(0))
	case "deep":
		fmt.Println(rec(1000000))
	case "slicebounds":
		a := []int{1, 2, 3}
		i, j := 3, 1
		fmt.Println(a[i:j])
	case "makeslice":
		n := -1
		fmt.Println(len(make([]int, n)))
	case "closeclosed":
		c := make(chan int)
		close(c)
		close(c)
	case "stderr":
		fmt.Fprintln(os.Stderr, "to err")
		println("p", 1)
	case "concurrentmap":
		m := map[int]int{}
		for k := range 3 {
			m[k] = k
		}
		fmt.Println(len(m))
	case "wrap-runtime":
		defer func() {
			e := recover().(runtime.Error)
			panic(fmt.Errorf("wrapped: %w", e))
		}()
		var a []int
		_ = a[len(os.Args)]
	case "noargs-return":
		return
	}
	fmt.Println("end")
}
