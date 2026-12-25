package main

import "fmt"

func use(p *int, v int) { fmt.Println(*p + v) }

func deferIt(pp ***int, v int) {
	defer use(**pp, v)
	***pp = 5
}

func goIt(pp ***int, v int, done chan bool) {
	go func(p **int) { use(*p, v); done <- true }(*pp)
}

func direct(pp ***int, v int) { use(**pp, v) }

func main() {
	x := 1
	p := &x
	q := &p
	deferIt(&q, 10)
	done := make(chan bool)
	goIt(&q, 20, done)
	<-done
	direct(&q, 30)
}
