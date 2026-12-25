// fcsem2: isolates the two readings fcsem's base and F-run arms shared against Go (so not the route's): row 5's
// errors.As(err, &runtime.Error) on a recovered nil-dereference panic, and row 6's debug.Stack panic frame.
package main

import (
	"errors"
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
)

type T struct{ x int }

func deref(p *T) int { return p.x }

func main() {
	func() {
		defer func() {
			e := recover()
			_, direct := e.(runtime.Error)
			err, isErr := e.(error)
			var re runtime.Error
			as := isErr && errors.As(err, &re)
			fmt.Printf("nil-deref: type=%T direct=%v isError=%v errorsAs=%v\n", e, direct, isErr, as)
		}()
		deref(nil)
	}()
	func() {
		defer func() {
			e := recover()
			err := e.(error)
			var re runtime.Error
			fmt.Printf("explicit runtime.Error value: errorsAs=%v\n", errors.As(fmt.Errorf("wrap: %w", err), &re))
		}()
		var m map[string]int
		m["x"] = 1
	}()
	func() {
		defer func() {
			recover()
			for _, line := range strings.Split(string(debug.Stack()), "\n") {
				if strings.Contains(line, "panic") {
					fmt.Println("stack line:", strings.TrimSpace(line))
				}
			}
		}()
		panic("s")
	}()
}
