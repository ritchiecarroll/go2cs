package main

import (
	"fmt"
	"sync"
	"unsafe"
)

// An untyped nil handed to a go or defer call that converts in the temp-parameter (lambda) form. The form is taken
// for a callee with results, for a value-receiver method, and for a builtin. x/crypto ssh's mux_test spawns
// `go a.SendRequest("hello", false, nil)`, a pointer method with three results.

var wg sync.WaitGroup

type conn struct{ name string }

// A pointer method with results: the lambda form.
func (c *conn) send(name string, payload []byte) (bool, error) {
	defer wg.Done()
	fmt.Println("send", c.name, name, payload == nil, len(payload))
	return true, nil
}

// A value-receiver method with no results: the lambda form as well.
func (c conn) slots(m map[string]int, e error, f func() int, ch chan int) {
	defer wg.Done()
	fmt.Println("slots", c.name, m == nil, e == nil, f == nil, ch == nil)
}

// A function with results: the lambda form.
func count(s []string, m map[int]bool, e error) int {
	defer wg.Done()
	fmt.Println("count", s == nil, m == nil, e == nil)
	return len(s) + len(m)
}

// A named nil-able type, and unsafe.Pointer, which is not a Go pointer type (*T) and takes the cast as well.
type MyMap map[string]int

// A function with results over both: the lambda form.
func raw(p unsafe.Pointer, m MyMap) int {
	defer wg.Done()
	fmt.Println("raw", p == nil, m == nil)
	return len(m)
}

// The pointer-slot control: a nil for a pointer keeps golib's nil.
func ptr(p *int, tag int) error {
	defer wg.Done()
	fmt.Println("ptr", p == nil, tag)
	return nil
}

// The method-group control: no results and a pointer receiver, so the call is handed over as a method group.
func (c *conn) group(s []byte, e error) {
	defer wg.Done()
	fmt.Println("group", c.name, s == nil, e == nil)
}

func spawn() {
	a := &conn{"a"}
	b := conn{"b"}

	wg.Add(1)
	go a.send("hello", nil)
	wg.Wait()

	wg.Add(1)
	go b.slots(nil, nil, nil, nil)
	wg.Wait()

	wg.Add(1)
	go count(nil, nil, nil)
	wg.Wait()

	wg.Add(1)
	go raw(nil, nil)
	wg.Wait()

	wg.Add(1)
	go ptr(nil, 1)
	wg.Wait()

	wg.Add(1)
	go a.group(nil, nil)
	wg.Wait()
}

func deferred() {
	a := &conn{"da"}
	b := conn{"db"}

	// Deferred calls run last-in first-out, after the line below.
	wg.Add(6)
	defer a.group(nil, nil)
	defer ptr(nil, 2)
	defer raw(nil, nil)
	defer count(nil, nil, nil)
	defer b.slots(nil, nil, nil, nil)
	defer a.send("world", nil)
	fmt.Println("deferred body")
}

func main() {
	spawn()
	deferred()
	wg.Wait()
	fmt.Println("done")
}
