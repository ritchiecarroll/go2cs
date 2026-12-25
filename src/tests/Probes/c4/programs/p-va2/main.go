package main

import "fmt"

type Hook func() error

func more[E any](s []E, e E) []E { return append(s, e) }

func main() {
	h := more([]Hook{}, func() error { return nil })
	fmt.Printf("%T %d\n", h, len(h))
}
