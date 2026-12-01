package main

import "fmt"

type N int

func (n N) send(ch chan<- int) { ch <- int(n) }

func main() {
	ch := make(chan int, 20)
	for i := range 20 {
		n := N(i)
		go n.send(ch)
		n = -1000
	}
	sum := 0
	for range 20 {
		sum += <-ch
	}
	fmt.Println("sum", sum)
}
