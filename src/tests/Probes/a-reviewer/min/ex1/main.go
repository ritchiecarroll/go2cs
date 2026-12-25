// How a program ends: os.Exit, an unrecovered panic, Goexit in main, main returning with goroutines alive.
// The mode is the first argument; the runner compares standard output, the exit code and the panic lines.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"
)

var errBase = errors.New("base")

type myErr struct{ code int }

func (e myErr) Error() string { return fmt.Sprint("myErr ", e.code) }

type str5 int

func (s str5) String() string { return fmt.Sprint("str5(", int(s), ")") }

type S string

func idx(n int) int { return n }

func main() {
	mode := "none"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	defer fmt.Println("main deferred")
	fmt.Println("start", mode)
	switch mode {
	case "exit":
		defer fmt.Println("never")
		os.Exit(3)
	case "exit0":
		os.Exit(0)
	case "string":
		panic("boom")
	case "error":
		panic(fmt.Errorf("wrap: %w", errBase))
	case "myerr":
		panic(myErr{3})
	case "stringer":
		panic(str5(5))
	case "int":
		panic(42)
	case "namedstring":
		panic(S("x"))
	case "float":
		panic(2.5)
	case "nil":
		panic(nil)
	case "repanic":
		func() {
			defer func() {
				r := recover()
				fmt.Println("recovered", r)
				panic(r)
			}()
			panic("first")
		}()
	case "replace":
		defer func() { panic("second") }()
		panic("first")
	case "index":
		xs := []int{1, 2, 3}
		fmt.Println(xs[idx(5)])
	case "nilmap":
		var m map[string]int
		m["a"] = 1
	case "nilptr":
		var p *myErr
		fmt.Println(p.code)
	case "divide":
		fmt.Println(10 / idx(0))
	case "assert":
		var x any = 5
		fmt.Println(x.(string))
	case "closed":
		c := make(chan int)
		close(c)
		close(c)
	case "goroutine":
		go func() { panic("in goroutine") }()
		time.Sleep(5 * time.Second)
		fmt.Println("not reached")
	case "goexit":
		go func() {
			time.Sleep(50 * time.Millisecond)
			fmt.Println("other done")
		}()
		runtime.Goexit()
	case "deadlock":
		c := make(chan int)
		<-c
	case "exitindefer":
		defer os.Exit(4)
		panic("lost")
	case "exitrecovered":
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("fatal:", r)
				os.Exit(7)
			}
		}()
		panic("coded")
	case "mainreturns":
		go func() {
			time.Sleep(3 * time.Second)
			fmt.Println("late goroutine")
		}()
	case "logfatal":
		log.SetFlags(0)
		log.Fatal("fatal by log")
	case "logpanic":
		log.SetFlags(0)
		log.Panic("panic by log")
	case "stderr":
		fmt.Fprintln(os.Stderr, "to stderr")
	case "exitingoroutine":
		go func() { os.Exit(5) }()
		time.Sleep(5 * time.Second)
	}
	fmt.Println("end")
}
