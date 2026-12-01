package main

import (
	"fmt"
	"sync"
)

type T struct{ n int }

func (t T) show(wg *sync.WaitGroup, ch chan<- int) { defer wg.Done(); ch <- t.n }
func (t *T) pshow(wg *sync.WaitGroup, ch chan<- int) { defer wg.Done(); ch <- t.n * 100 }

type N int

func (n N) send(wg *sync.WaitGroup, ch chan<- int) { defer wg.Done(); ch <- int(n) * 1000 }

func main() {
	var wg sync.WaitGroup
	ch := make(chan int, 10)
	t := T{1}
	n := N(3)
	wg.Add(3)
	go t.show(&wg, ch)
	go t.pshow(&wg, ch)
	go n.send(&wg, ch)
	t.n = 2
	n = 4
	wg.Wait()
	close(ch)
	sum := 0
	for v := range ch {
		sum += v
	}
	fmt.Println("sum", sum)
	// go with func value evaluated at statement
	f := func(x int) { defer wg.Done(); fmt.Println("f1", x) }
	wg.Add(1)
	x := 5
	go f(x)
	x = 6
	wg.Wait()
	_ = x
}
