// Line directives and compiler directives in comments: they change reported positions and nothing else.
package main

import (
	"fmt"
	"runtime"
	"strings"
)

//go:noinline
func where() string {
	_, file, line, _ := runtime.Caller(1)
	return fmt.Sprint(file[strings.LastIndexAny(file, `/\`)+1:], ":", line)
}

//line other.go:100
func a() string { return where() }

func b() string {
	x := 1
	/*line inline.go:7:3*/ y := x + 1
	//line third.go:50
	z := y + 1 // still counted from third.go
	return fmt.Sprint(x, y, z, " ", where())
}

//go:nosplit
func c(n int) int { return n * 2 }

//go:generate echo nothing
//nolint:all
//export notExported
func d() string { return "d" }

func main() {
	fmt.Println("01", a())
	fmt.Println("02", b())
	fmt.Println("03", c(4), d())
	//line last.go:1
	fmt.Println("04", where())
}
