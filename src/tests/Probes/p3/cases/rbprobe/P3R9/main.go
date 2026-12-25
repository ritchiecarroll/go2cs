// Review probe: headers given computed numbers on several goroutines at once, with collections running.
package main

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

var right, wrong, refused atomic.Int64

//go:noinline
func wordsAt(n uintptr, l, c int) []int64 {
	h := reflect.SliceHeader{Data: n, Len: l, Cap: c}
	return *(*[]int64)(unsafe.Pointer(&h))
}

//go:noinline
func textAt(n uintptr, l int) string {
	h := reflect.StringHeader{Data: n, Len: l}
	return *(*string)(unsafe.Pointer(&h))
}

var mu sync.Mutex
var texts = map[string]int{}

func check(kind string, f func() bool) {
	defer func() {
		if r := recover(); r != nil {
			refused.Add(1)
			mu.Lock()
			texts[kind+": "+fmt.Sprint(r)]++
			mu.Unlock()
		}
	}()
	if f() {
		right.Add(1)
	} else {
		wrong.Add(1)
	}
}

func worker(id int, shared []int64, wg *sync.WaitGroup) {
	defer wg.Done()
	var kept [][]int64
	for i := 0; i < 400; i++ {
		a := make([]int64, 8+i%3)
		for k := range a {
			a[k] = int64(id*1000000 + i*10 + k)
		}
		off := i % 7
		check("own array", func() bool {
			v := wordsAt(uintptr(unsafe.Pointer(&a[0]))+8*uintptr(off), 1, 1)
			return v[0] == int64(id*1000000+i*10+off)
		})
		check("shared array", func() bool {
			v := wordsAt(uintptr(unsafe.Pointer(&shared[0]))+8*uintptr(i%64), 2, 2)
			return v[0] == int64(i%64) && v[1] == int64(i%64+1)
		})
		s := fmt.Sprint("goroutine ", id, " text ", i)
		check("string", func() bool {
			return textAt(uintptr(unsafe.Pointer(unsafe.StringData(s)))+10, len(s)-10) == s[10:]
		})
		if i%4 == 0 {
			kept = append(kept, a)
		}
		if i%100 == 99 {
			kept = kept[:0]
		}
		runtime.KeepAlive(a)
	}
}

func main() {
	shared := make([]int64, 66)
	for i := range shared {
		shared[i] = int64(i)
	}
	stop := make(chan struct{})
	var collector sync.WaitGroup
	collector.Add(1)
	go func() {
		defer collector.Done()
		var junk [][]byte
		for {
			select {
			case <-stop:
				return
			default:
			}
			junk = junk[:0]
			for i := 0; i < 200; i++ {
				junk = append(junk, make([]byte, 1024))
			}
			runtime.GC()
		}
	}()
	var wg sync.WaitGroup
	for id := 1; id <= 8; id++ {
		wg.Add(1)
		go worker(id, shared, &wg)
	}
	wg.Wait()
	close(stop)
	collector.Wait()
	fmt.Println("right", right.Load(), "wrong", wrong.Load(), "refused", refused.Load())
	for text, count := range texts {
		fmt.Println(count, text)
	}
}
