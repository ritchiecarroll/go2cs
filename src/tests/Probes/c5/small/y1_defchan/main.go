package main

import (
	"fmt"
	"sync"
	"time"
)

type sem chan struct{}

func main() {
	s := make(sem)
	var wg sync.WaitGroup
	for range 400 {
		wg.Go(func() { s <- struct{}{} })
	}
	time.Sleep(200 * time.Millisecond)
	for range 400 {
		<-s
	}
	wg.Wait()
	fmt.Println("done")
}
