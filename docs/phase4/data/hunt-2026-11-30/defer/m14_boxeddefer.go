package main

import (
	"fmt"
	"sync"
)

type T struct{ n int }

func (t T) show(tag string) { fmt.Println(tag, t.n) }

func keep(p *T) { _ = p }

func main() {
	t := T{1}
	keep(&t)
	defer t.show("defer")
	var wg sync.WaitGroup
	wg.Add(1)
	go func(f func(string)) { defer wg.Done(); f("go-arg") }(t.show)
	wg.Wait()
	t.n = 5
}
