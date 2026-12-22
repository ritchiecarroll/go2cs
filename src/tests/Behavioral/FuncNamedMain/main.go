// A function named Main beside main, as in `os.Exit(Main())`: C# keeps the name Main for the entry point, so every use
// of the function binds the function and not the program.
package main

import (
	"fmt"
	"os"
)

type app struct{ name string }

func (a *app) Main(code int) int {
	fmt.Println("app", a.name)
	return code + depth
}

var depth int

var code = Main

// Main runs the program and returns its exit code.
func Main(args ...string) int {
	depth++
	fmt.Println("Main", depth, args)
	if depth < 3 {
		return Main(append(args, "again")...)
	}
	return depth
}

func each(n int, f func(...string) int) (total int) {
	for range n {
		total += f("each")
	}
	return total
}

func shadow() string {
	Main := func(s string) string { return "local " + s }
	return Main("x")
}

func main() {
	defer Main("not reached: os.Exit runs no defers")
	fmt.Println(Main())
	f := Main
	fmt.Println(f("value"), code("var"), each(2, Main))
	func() {
		defer Main("deferred")
	}()
	done := make(chan int)
	go func() { done <- Main("goroutine") }()
	fmt.Println(<-done, shadow())
	a := &app{"a"}
	run := a.Main
	fmt.Println(a.Main(1), run(2), (*app).Main(a, 3))
	os.Exit(Main("exit"))
}
