package lib

// Run starts f on a goroutine and waits for its answer.
func Run(f func() int) int {
	c := make(chan int)
	go func() { c <- f() }()
	return <-c
}
