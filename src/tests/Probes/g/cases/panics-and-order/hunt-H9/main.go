package main

import (
	"errors"
	"fmt"
	"os"
	"runtime"
)

func helper() any { return recover() }

func indirect() (r any) {
	defer func() { r = helper() }()
	defer func() { recover() }()
	panic("x")
}

func notDirect() (got any) {
	defer func() {
		got = func() any { return recover() }()
		recover()
	}()
	panic("y")
}

func named() (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
			n = -1
		}
	}()
	n = 5
	panic("boom")
}

func order() {
	for i := 0; i < 3; i++ {
		defer fmt.Print(i, " ")
	}
	x := 1
	defer fmt.Println("arg evaluated at defer:", x)
	x = 2
	defer func() { fmt.Println("closure sees:", x) }()
}

func replace() (msg string) {
	defer func() { msg = fmt.Sprint(recover()) }()
	defer func() { panic("second") }()
	panic("first")
}

func repanicSame() (msg string) {
	defer func() { msg = fmt.Sprint("outer got: ", recover()) }()
	defer func() {
		r := recover()
		panic(r)
	}()
	panic(errors.New("e1"))
}

func goexitRuns() {
	done := make(chan []string)
	go func() {
		var log []string
		defer func() { done <- log }()
		defer func() { log = append(log, fmt.Sprint("recover in Goexit:", recover())) }()
		defer func() { log = append(log, "deferred ran") }()
		runtime.Goexit()
		log = append(log, "unreachable")
	}()
	fmt.Println(<-done)
}

func recoverReturnsNilOutsidePanic() { fmt.Println("recover outside panic:", recover()) }

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "replace":
			defer func() { panic("second") }()
			panic("first")
		case "repanic":
			defer func() { panic(recover()) }()
			panic("again")
		case "deferpanic":
			defer fmt.Println("deferred print runs")
			panic("top")
		}
		return
	}
	fmt.Println("indirect:", indirect())
	fmt.Println("nested func literal:", notDirect())
	fmt.Println(named())
	order()
	fmt.Println("replace:", replace())
	fmt.Println(repanicSame())
	goexitRuns()
	recoverReturnsNilOutsidePanic()
	func() {
		defer func() {
			r := recover()
			err, ok := r.(error)
			fmt.Println("recovered error kept identity:", ok, errors.Is(err, os.ErrNotExist))
		}()
		panic(fmt.Errorf("wrap: %w", os.ErrNotExist))
	}()
}
