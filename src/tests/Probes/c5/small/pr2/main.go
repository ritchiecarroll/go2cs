package main

import (
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"unsafe"
)

func cmp[T comparable](name string, fresh, used, used2 *T) {
	fmt.Println(name, "DeepEqual fresh/used", reflect.DeepEqual(fresh, used), "used/used", reflect.DeepEqual(used, used2),
		"== fresh/used", *fresh == *used, "used/used", *used == *used2, "IsZero", reflect.ValueOf(used).Elem().IsZero())
}

func deep(name string, fresh, used, used2 any) {
	fmt.Println(name, "DeepEqual fresh/used", reflect.DeepEqual(fresh, used), "used/used", reflect.DeepEqual(used, used2),
		"IsZero", reflect.ValueOf(used).Elem().IsZero())
}

type job struct {
	Name string
	wg   sync.WaitGroup
}

type jobm struct {
	Name string
	mu   sync.RWMutex
}

func main() {
	mk := func() *sync.WaitGroup { w := new(sync.WaitGroup); w.Add(1); w.Done(); w.Wait(); return w }
	cmp("WaitGroup idle", new(sync.WaitGroup), mk(), mk())
	ad := func() *sync.WaitGroup { w := new(sync.WaitGroup); w.Add(1); return w }
	cmp("WaitGroup one", new(sync.WaitGroup), ad(), ad())
	mu := func() *sync.Mutex { w := new(sync.Mutex); w.Lock(); w.Unlock(); return w }
	cmp("Mutex idle", new(sync.Mutex), mu(), mu())
	rw := func() *sync.RWMutex { w := new(sync.RWMutex); w.Lock(); w.Unlock(); w.RLock(); w.RUnlock(); return w }
	cmp("RWMutex idle", new(sync.RWMutex), rw(), rw())
	on := func() *sync.Once { w := new(sync.Once); w.Do(func() {}); return w }
	cmp("Once done", new(sync.Once), on(), on())
	i64 := func() *atomic.Int64 { w := new(atomic.Int64); w.Store(3); return w }
	cmp("Int64", new(atomic.Int64), i64(), i64())
	mp := func() *sync.Map { w := new(sync.Map); w.Store(1, 2); w.Delete(1); return w }
	deep("Map emptied", new(sync.Map), mp(), mp())
	mr := func() *sync.Map { w := new(sync.Map); w.Load(1); return w }
	deep("Map read", new(sync.Map), mr(), mr())
	pl := func() *sync.Pool { w := new(sync.Pool); w.Get(); return w }
	deep("Pool got", new(sync.Pool), pl(), pl())
	jw := func() *job { j := &job{Name: "a"}; j.wg.Add(1); j.wg.Done(); return j }
	deep("job", &job{Name: "a"}, jw(), jw())
	jm := func() *jobm { j := &jobm{Name: "a"}; j.mu.Lock(); j.mu.Unlock(); return j }
	deep("jobm", &jobm{Name: "a"}, jm(), jm())
	fmt.Println(unsafe.Sizeof(sync.WaitGroup{}), unsafe.Sizeof(sync.Pool{}), unsafe.Sizeof(sync.Map{}), unsafe.Sizeof(sync.RWMutex{}), unsafe.Sizeof(sync.Cond{}))
	// a copy of a WaitGroup in use is a group of its own in Go
	var a sync.WaitGroup
	a.Add(1)
	b := a
	b.Done()
	fmt.Println("copy", a == b)
}
