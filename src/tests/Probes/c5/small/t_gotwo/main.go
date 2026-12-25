package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var once sync.Once

func slow() { time.Sleep(200 * time.Millisecond) }

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func() { once.Do(slow); wg.Done() }()
	}
	wg.Wait()
	r, w, _ := os.Pipe()
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() { var b [1]byte; r.Read(b[:]); wg.Done() }()
	}
	time.Sleep(100 * time.Millisecond)
	w.Write(make([]byte, 100))
	wg.Wait()
	fmt.Println("done")
}
