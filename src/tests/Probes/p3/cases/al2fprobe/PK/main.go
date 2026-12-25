package main

import "fmt"

type point struct{ x, y int }

func (p *point) Move(d int)         { p.x += d }
func (p *point) Later(c chan<- int) { c <- p.x * 10 }

type outer struct {
	*point
	name string
}

func deferred() (out int) {
	o := outer{&point{5, 5}, "o"}
	defer func() { out = o.x }()
	defer o.Move(7)
	return 0
}

func main() {
	c := make(chan int, 1)
	o := outer{&point{8, 9}, "o"}
	go o.Later(c)
	fmt.Println(deferred(), <-c)
}
