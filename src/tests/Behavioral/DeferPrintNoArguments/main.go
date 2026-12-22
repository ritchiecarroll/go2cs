// The built-ins print and println called with no arguments by a defer or a go statement. golib declares both with a
// params array, so neither converts to the delegate those statements take and the converter wraps the call. They write
// to standard error; standard output shows that the statements around them run in order.
package main

import (
	"fmt"
	"sync"
)

func deferred() {
	defer fmt.Println("deferred first, runs last")
	defer println()
	defer print()
	defer println("with an argument")
	fmt.Println("body")
}

func inLoop() (n int) {
	defer func() { n *= 10 }()
	for i := range 3 {
		defer println()
		n += i
	}
	return n
}

func recovers() {
	defer func() { fmt.Println("recovered", recover()) }()
	defer println()
	panic("p")
}

func main() {
	deferred()
	fmt.Println(inLoop())
	recovers()
	go println()
	go print()
	var wg sync.WaitGroup
	wg.Add(1)
	go wg.Done()
	wg.Wait()

	// A function of the program's own that has the built-in's name takes the plain form.
	println := func() { fmt.Println("own println") }
	defer println()
	fmt.Println("done")
}
