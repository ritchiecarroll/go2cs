package main

import "fmt"

type filters []func(level int, args ...any) bool

func quiet(level int, args ...any) bool { return level < 2 && len(args) > 0 }

func main() {
	var f filters
	g := quiet
	f = append(f, g, func(level int, args ...any) bool { return false })
	fmt.Println(len(f), f[0](1, "a"), f[1](1))
}
