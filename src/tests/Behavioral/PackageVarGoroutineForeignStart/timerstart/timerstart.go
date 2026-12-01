// Package timerstart waits, in an initializer, for a goroutine that time.AfterFunc starts.
package timerstart

import "time"

var base = 3

// Timed is computed on the timer's goroutine from base.
var Timed = after()

func after() int {
	c := make(chan int)
	time.AfterFunc(0, func() { c <- base + 3 })
	return <-c
}
