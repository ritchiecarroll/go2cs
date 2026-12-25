package main

import (
	"fmt"
	"runtime"
	"time"
)

func derefLoop() {
	sum := 0
	start := time.Now()
	for i := 0; i < 200000; i++ {
		x := new(A8)
		x[i%8] = byte(i)
		var bpa BPA = x
		w := *(*A8)(bpa)
		w[i%8]++
		sum += int(w[i%8]) - int(x[i%8])
		if i%50000 == 0 {
			runtime.GC()
		}
	}
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Println("deref loop:", sum, time.Since(start) < 30*time.Second)
	fmt.Fprintln(stderrw{}, "loop wall", time.Since(start), "heapMB", ms.HeapAlloc>>20)
}

type stderrw struct{}

func (stderrw) Write(p []byte) (int, error) { print(string(p)); return len(p), nil }
