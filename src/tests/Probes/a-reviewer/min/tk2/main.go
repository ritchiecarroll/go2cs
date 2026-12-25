// Eight goroutines walk shared structs by offset while each also makes short views of them and of their fields, and a
// ninth forces collections: no walk may fail or read another struct's value.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

type inner struct{ x, y int32 }
type msg struct {
	a   int64
	in  inner
	b   string
	arr [3]inner
}
type state struct {
	a   int64
	in  inner
	b   string
	arr [3]inner
}
type pointer struct{ p unsafe.Pointer }

func (p pointer) apply(off uintptr) pointer { return pointer{unsafe.Pointer(uintptr(p.p) + off)} }

var (
	offIn  = unsafe.Offsetof(msg{}.in)
	offY   = unsafe.Offsetof(inner{}.y)
	offB   = unsafe.Offsetof(msg{}.b)
	offArr = unsafe.Offsetof(msg{}.arr)
	szIn   = unsafe.Sizeof(inner{})
)

func main() {
	const shared = 64
	msgs := make([]*msg, shared)
	for i := range msgs {
		n := int32(i * 100)
		msgs[i] = &msg{a: int64(n), in: inner{n + 1, n + 2}, b: fmt.Sprint("s", n), arr: [3]inner{{n + 10, n + 11}, {n + 20, n + 21}, {n + 30, n + 31}}}
	}
	var failed, wrong, walks atomic.Int64
	var firstPanic atomic.Value
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := g; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				m := msgs[i%shared]
				n := int32((i % shared) * 100)
				func() {
					defer func() {
						if r := recover(); r != nil {
							failed.Add(1)
							firstPanic.CompareAndSwap(nil, fmt.Sprint(r))
						}
					}()
					st := (*state)(unsafe.Pointer(m))
					p := pointer{unsafe.Pointer(m)}
					y := *(*int32)(p.apply(offIn + offY).p)
					b := *(*string)(p.apply(offB).p)
					e := *(*int32)(p.apply(offArr + 2*szIn + offY).p)
					inView := (*inner)(unsafe.Pointer(&m.in))
					fromField := *(*int32)(pointer{unsafe.Pointer(&m.in)}.apply(offY).p)
					local := &msg{a: int64(i)}
					la := *(*int64)(pointer{unsafe.Pointer(local)}.apply(0).p)
					if y != n+2 || len(b) < 2 || e != n+31 || st.a != int64(n) || inView.x != n+1 || fromField != n+2 || la != int64(i) {
						wrong.Add(1)
					}
					walks.Add(1)
				}()
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				runtime.GC()
			}
		}
	}()
	time.Sleep(40 * time.Second)
	close(stop)
	wg.Wait()
	fp, _ := firstPanic.Load().(string)
	fmt.Println("failed", failed.Load(), "wrong", wrong.Load(), "walked", walks.Load() > 1000, fp)
	println("walks:", walks.Load())
}
