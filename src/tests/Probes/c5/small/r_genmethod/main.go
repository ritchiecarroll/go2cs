package main

import (
	"fmt"
	"sync"
	"time"
)

type queue[T any] struct{ c chan T }

func (q *queue[T]) pop() T { return <-q.c }

func main() {
	var wg sync.WaitGroup
	q := &queue[int]{make(chan int)}
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { q.pop(); wg.Done() }()
	}
	time.Sleep(200 * time.Millisecond)
	close(q.c)
	wg.Wait()
	fmt.Println("done")
}
