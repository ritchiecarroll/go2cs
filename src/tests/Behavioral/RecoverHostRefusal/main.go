package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
)

type handler struct {
	name string
	run  func() int
}

// serve is a server's loop body: one handler that panics must not end the others.
func serve(h handler) (result string) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		text, isString := r.(string)
		_, isError := r.(error)
		_, isRuntime := r.(runtime.Error)
		result = fmt.Sprint("recovered, string ", isString, ", error ", isError, ", runtime.Error ", isRuntime,
			", names go2cs ", strings.HasPrefix(text, "go2cs: "))
	}()
	return fmt.Sprint("answered ", h.run())
}

func wrapped(run func() int) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			n, err = -1, errors.New("handler failed")
		}
	}()
	return run(), nil
}

func order(run func() int) {
	defer fmt.Println("order: outer recovered:", recovered(run))
	defer fmt.Println("order: deferred first")
}

func recovered(run func() int) (ok bool) {
	defer func() { ok = recover() != nil }()
	defer func() {
		r := recover()
		fmt.Println("inner sees it:", r != nil)
		panic(r)
	}()
	run()
	return false
}

func main() {
	handlers := []handler{
		{"fine", func() int { return 7 }},
		{"unsupported", unsupported},
		{"unsupportedOnSystem", unsupportedOnSystem},
		{"unsupportedInInitializer", unsupportedInInitializer},
		{"refusedInInitializer", refusedInInitializer},
		{"noCode", noCode},
		{"fine again", func() int { return 8 }},
	}

	// Twice: .NET keeps a failed initializer's exception and raises it at every later use.
	for round := 1; round <= 2; round++ {
		for _, h := range handlers {
			fmt.Println(round, h.name+":", serve(h))
		}
	}

	fmt.Println(wrapped(unsupported))
	fmt.Println(wrapped(refusedInInitializer))
	fmt.Println(wrapped(func() int { return 3 }))
	order(unsupportedOnSystem)

	results := make(chan string)
	for _, h := range handlers {
		go func() { results <- serve(h) }()
	}
	count := 0
	for range handlers {
		if strings.HasPrefix(<-results, "recovered") {
			count++
		}
	}
	fmt.Println("goroutines recovered:", count)

	defer fmt.Println("deferred calls run before the program ends")
	unsupported()
	fmt.Println("not reached")
}
