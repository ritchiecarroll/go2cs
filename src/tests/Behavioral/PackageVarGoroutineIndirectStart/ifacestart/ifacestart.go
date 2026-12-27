// Package ifacestart starts its goroutine through an interface method.
package ifacestart

var base = 3

func start() int {
	c := make(chan int)
	go func() { c <- base * 2 }()
	return <-c
}

type starter interface{ start() int }

type real struct{}

func (real) start() int { return start() }

var s starter = real{}

// Answer waits for the goroutine.
var Answer = s.start()
