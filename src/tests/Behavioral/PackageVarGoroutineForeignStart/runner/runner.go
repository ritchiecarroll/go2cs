// Package runner runs a function on a goroutine and waits for its answer.
package runner

// Run starts f on a goroutine and returns what it answers.
func Run(f func() int) int {
	c := make(chan int)
	go func() { c <- f() }()
	return <-c
}
