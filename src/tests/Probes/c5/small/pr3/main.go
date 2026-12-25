package main

import (
	"fmt"
	"sync"
	"time"
)

type batch struct {
	wg sync.WaitGroup
}

func main() {
	var a batch
	a.wg.Add(1)
	b := a
	b.wg.Done()
	done := make(chan bool)
	go func() { a.wg.Wait(); done <- true }()
	select {
	case <-done:
		fmt.Println("a's Wait returned")
	case <-time.After(300 * time.Millisecond):
		fmt.Println("a still waits")
	}
	var r sync.RWMutex
	r.Lock()
	s := r
	s.Unlock()
	fmt.Println("RWMutex copy free, original free:", s.TryLock(), r.TryLock())
	var m sync.Mutex
	m.Lock()
	n := m
	n.Unlock()
	fmt.Println("Mutex copy free, original free:", n.TryLock(), m.TryLock())
}
