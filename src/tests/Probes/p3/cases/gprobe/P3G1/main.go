// Review probe: sync's locks promoted into generic structs, at several depths, through values and pointers.
package main

import (
	"fmt"
	"reflect"
	"sync"
)

type cache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}

func (c *cache[K, V]) put(k K, v V) {
	c.Lock()
	defer c.Unlock()
	if c.m == nil {
		c.m = map[K]V{}
	}
	c.m[k] = v
}

type layered struct{ cache[string, int] }
type top struct{ layered }
type byPointer[T any] struct{ *cache[string, T] }
type overTop[T any] struct {
	top
	extra T
}

type counted[T any] struct {
	sync.Mutex
	locks int
	v     T
}

func (c *counted[T]) Lock() { c.locks++; c.Mutex.Lock() }

type other struct{}

func (*other) Lock()   {}
func (*other) Unlock() {}

type tied[T any] struct {
	sync.Mutex
	other
	v T
}

type untied[T any] struct {
	tied[T]
	sync.RWMutex
}

func isLocker(v any) bool { _, ok := v.(sync.Locker); return ok }
func isRLocker(v any) bool {
	_, ok := v.(interface {
		RLock()
		RUnlock()
	})
	return ok
}

func held(l interface {
	TryLock() bool
	Unlock()
}) bool {
	if l.TryLock() {
		l.Unlock()
		return false
	}
	return true
}

func with[L sync.Locker](l L) bool { l.Lock(); defer l.Unlock(); return true }

func main() {
	var c cache[string, int]
	fmt.Println("01", isLocker(&c), isLocker(c), isRLocker(&c))
	c.Lock()
	fmt.Println("02 held after c.Lock:", held(&c))
	c.Unlock()
	var l sync.Locker = &c
	l.Lock()
	fmt.Println("03 held after l.Lock:", held(&c), held(&c.RWMutex))
	l.Unlock()
	fmt.Println("04 free:", held(&c))
	c.put("a", 1)
	fmt.Println("05", c.m)

	var la layered
	fmt.Println("06", isLocker(&la), isLocker(la))
	la.Lock()
	fmt.Println("07", held(&la), held(&la.cache), held(&la.cache.RWMutex))
	la.Unlock()
	var ll sync.Locker = &la
	ll.Lock()
	fmt.Println("08", held(&la.cache.RWMutex))
	ll.Unlock()
	la.put("b", 2)
	fmt.Println("09", la.m)

	var t top
	fmt.Println("10", isLocker(&t), isLocker(t))
	sync.Locker(&t).Lock()
	fmt.Println("11", held(&t.layered.cache.RWMutex))
	t.Unlock()

	bp := byPointer[float64]{&cache[string, float64]{}}
	fmt.Println("12", isLocker(bp), isLocker(&bp))
	sync.Locker(bp).Lock()
	fmt.Println("13", held(bp.cache), held(bp))
	bp.Unlock()
	bp2 := bp
	bp2.Lock()
	fmt.Println("14", held(bp))
	bp2.Unlock()

	var ot overTop[string]
	fmt.Println("15", isLocker(&ot), isLocker(ot))
	sync.Locker(&ot).Lock()
	fmt.Println("16", held(&ot.top.layered.cache.RWMutex))
	ot.Unlock()

	var ct counted[int]
	var cl sync.Locker = &ct
	cl.Lock()
	cl.Unlock()
	ct.Lock()
	ct.Unlock()
	fmt.Println("17 own Lock counted:", ct.locks)

	var ti tied[int]
	fmt.Println("18 tie:", isLocker(&ti))
	var un untied[int]
	fmt.Println("19 nearer:", isLocker(&un))
	sync.Locker(&un).Lock()
	fmt.Println("20", held(&un.RWMutex), held(&un.tied.Mutex))
	un.Unlock()

	fmt.Println("21", with(&la), with(bp))

	lock := c.Lock
	unlock := c.Unlock
	lock()
	fmt.Println("22", held(&c))
	unlock()
	f := (*cache[string, int]).Lock
	f(&c)
	fmt.Println("23", held(&c))
	c.Unlock()

	rt := reflect.TypeOf(&c)
	fmt.Println("24", rt.NumMethod(), reflect.TypeOf(c).NumMethod(), reflect.TypeOf(&la).NumMethod(), reflect.TypeOf(bp).NumMethod(), reflect.TypeOf(&ti).NumMethod())
	names := ""
	for i := 0; i < rt.NumMethod(); i++ {
		names += rt.Method(i).Name + " "
	}
	fmt.Println("25", names)
	reflect.ValueOf(&c).MethodByName("Lock").Call(nil)
	fmt.Println("26", held(&c))
	reflect.ValueOf(&c).MethodByName("Unlock").Call(nil)

	cs := []*cache[int, string]{{}, {}}
	lockers := []sync.Locker{cs[0], cs[1]}
	lockers[1].Lock()
	fmt.Println("27", held(cs[0]), held(cs[1]))
	lockers[1].Unlock()

	var wg sync.WaitGroup
	var cc cache[int, int]
	n := 0
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var l sync.Locker = &cc
			l.Lock()
			n++
			l.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("28", n)

	c.RLock()
	c.RLock()
	fmt.Println("29 two readers, a writer waits:", c.TryLock(), c.TryRLock())
	c.RUnlock()
	c.RUnlock()
	c.RUnlock()
	rl := c.RLocker()
	rl.Lock()
	fmt.Println("30", c.TryLock())
	rl.Unlock()
}
