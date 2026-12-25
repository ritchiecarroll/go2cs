package main

import "fmt"

type Hook func() error
type Hooks []Hook

func more[S ~[]E, E any](s S, e E) S { return append(s, e) }

func main() {
	h := more(Hooks(nil), func() error { return nil })
	fmt.Printf("%T %d\n", h, len(h))
}
