package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
)

type badErr struct{}

func (badErr) Error() string { panic("inside Error") }

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

func catch(what string, f func()) {
	defer func() {
		r := recover()
		re, isRE := r.(runtime.Error)
		e, isErr := r.(error)
		msg := ""
		if isErr {
			msg = e.Error()
		}
		fmt.Printf("%s: %T runtimeError=%v error=%v %q\n", what, r, isRE, isErr, msg)
		if isRE {
			fmt.Printf("   RuntimeError() callable, text %q\n", re.Error())
		}
	}()
	f()
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "baderr":
			panic(badErr{})
		case "nilptrerr":
			var e *myErr
			panic(e)
		case "wrapped":
			panic(fmt.Errorf("outer: %w", &myErr{"inner"}))
		}
		return
	}
	var s []int
	i := 3
	catch("index", func() { _ = s[i] })
	catch("slice", func() { _ = s[1:i] })
	var m map[string]int
	catch("nil map write", func() { m["a"] = 1 })
	var p *myErr
	catch("nil deref", func() { _ = p.msg })
	z := 0
	catch("divide", func() { _ = 10 / z })
	var a any = "x"
	catch("assert", func() { _ = a.(int) })
	catch("assert iface", func() { _ = a.(fmt.Stringer) })
	ch := make(chan int)
	close(ch)
	catch("send closed", func() { ch <- 1 })
	catch("close closed", func() { close(ch) })
	catch("negative make", func() { n := -1; _ = make([]int, n) })
	catch("shift", func() { n := -1; _ = 1 << n })
	catch("custom error", func() { panic(&myErr{"mine"}) })
	catch("errors.New", func() { panic(errors.New("plain")) })
	catch("strconv", func() { _, err := strconv.Atoi("x"); panic(err) })
	catch("nil panic", func() { panic(nil) })
	catch("conversion", func() { b := []int{1}; _ = [2]int(b) })
	func() {
		defer func() {
			r := recover()
			var ne *runtime.PanicNilError
			fmt.Println("PanicNilError:", errors.As(r.(error), &ne), r)
		}()
		panic(nil)
	}()
	func() {
		defer func() {
			err := recover().(error)
			var me *myErr
			fmt.Println("As through recover:", errors.As(err, &me), me.msg)
		}()
		panic(fmt.Errorf("w: %w", &myErr{"deep"}))
	}()
}
