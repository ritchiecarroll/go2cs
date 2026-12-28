// Package waits has an init function that waits for a goroutine which calls this package.
package waits

var base = 7

type number struct{ n int }

func (x number) square() int { return x.n * x.n }

// Result is what the goroutine sent.
var Result int

func init() {
	done := make(chan int)
	go func() { done <- number{base}.square() }()
	Result = <-done
}
