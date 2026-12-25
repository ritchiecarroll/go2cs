package main

import "fmt"

type ByName map[string]func(args ...any) (string, error)

func main() {
	m := ByName{"p": func(args ...any) (string, error) { return fmt.Sprint(args...), nil }}
	fmt.Println(m["p"](1, 2))
	fmt.Printf("%T\n", m)
}
