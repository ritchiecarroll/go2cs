package main

import "fmt"

type Hook func(names ...string) int
type Hooks []Hook
type ByName map[string]func(args ...any) (string, error)
type One [2]func(args ...int)

func main() {
	h := Hooks{func(names ...string) int { return len(names) }}
	h = append(h, func(names ...string) int { return 3 })
	for _, f := range h {
		fmt.Println(f("a", "b"))
	}
	m := ByName{"p": func(args ...any) (string, error) { return fmt.Sprint(args...), nil }}
	fmt.Println(m["p"](1, 2))
	var o One
	o[0] = func(args ...int) { fmt.Println(len(args)) }
	o[0](1, 2, 3)
}
