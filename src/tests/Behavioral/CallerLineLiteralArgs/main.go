// The line of a call that passes a literal to an `any` parameter, some lines below the start of its statement. go2cs-gen puts a
// method of its own in the place of such a call, and the line is the call's all the same.
package main

import (
	"fmt"
	"runtime"
)

func line() int { _, _, l, _ := runtime.Caller(2); return l }

func entry(description any, args ...any) string {
	return fmt.Sprint(description, "@", line(), len(args))
}

func describe(name string, args ...any) {
	fmt.Println(name)
	for _, a := range args {
		if s, ok := a.(string); ok {
			fmt.Println("  ", s)
		}
	}
}

func main() {
	describe("after a func literal", func(a, b int) {
		if a != b {
			fmt.Println("unequal")
		}
	}, entry("one", 1, 2), entry("two", 2, 2))

	describe("a line each",
		entry("one", 1),
		entry("two"),
		entry(3, "x", nil))

	s := []string{
		entry("first", true),
		entry("second", false),
	}
	fmt.Println(s)

	fmt.Println(entry("own line", 1),
		entry("own line", 1))

	middlewareLines()
}
