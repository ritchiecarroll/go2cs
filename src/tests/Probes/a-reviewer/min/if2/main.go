// Eight goroutines read one interface variable while another reads its header through a view, and each stores the
// words of an interface of its own while the collector runs.
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

type eface struct {
	rtype unsafe.Pointer
	data  unsafe.Pointer
}
type valuer interface{ Val() int }
type pt struct{ x, y int }

func (p *pt) Val() int { return p.x + p.y }

func typeWord(i any) unsafe.Pointer { return (*eface)(unsafe.Pointer(&i)).rtype }

var shared any = &pt{1, 2}
var sharedV valuer = &pt{3, 4}

func main() {
	ptType := typeWord((*pt)(nil))
	var bad, panics, views atomic.Int64
	var first atomic.Value
	done := make(chan bool)
	var side sync.WaitGroup
	side.Add(2)
	go func() {
		defer side.Done()
		for {
			select {
			case <-done:
				return
			default:
				runtime.GC()
			}
		}
	}()
	go func() {
		defer side.Done()
		for {
			select {
			case <-done:
				return
			default:
				e := (*eface)(unsafe.Pointer(&shared))
				if e.rtype != ptType || (*pt)(e.data).y != 2 {
					bad.Add(1)
				}
				views.Add(1)
			}
		}
	}()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mine := [2]*pt{{g, 1}, {g, 2}}
			var own any
			for i := 0; i < 20000; i++ {
				func() {
					defer func() {
						if r := recover(); r != nil {
							panics.Add(1)
							first.CompareAndSwap(nil, fmt.Sprint(r))
						}
					}()
					p, ok := shared.(*pt)
					if !ok || p.x != 1 || shared.(valuer).Val() != 3 || sharedV.Val() != 7 {
						bad.Add(1)
					}
					switch v := shared.(type) {
					case *pt:
						if v.y != 2 {
							bad.Add(1)
						}
					default:
						bad.Add(1)
					}
					e := (*eface)(unsafe.Pointer(&own))
					if i%2 == 0 {
						e.rtype = ptType
						e.data = unsafe.Pointer(mine[i%4/2])
					} else {
						e.data = unsafe.Pointer(mine[i%4/2])
						e.rtype = ptType
					}
					if q, isPt := own.(*pt); !isPt || q != mine[i%4/2] || q.x != g {
						bad.Add(1)
					}
				}()
			}
		}()
	}
	wg.Wait()
	close(done)
	side.Wait()
	f, _ := first.Load().(string)
	fmt.Println("bad", bad.Load(), "panics", panics.Load(), "viewed", views.Load() > 0, f)
}
