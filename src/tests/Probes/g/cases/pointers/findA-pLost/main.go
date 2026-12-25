package main

import (
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"unsafe"
)

type Enum int32
type word struct{ p unsafe.Pointer }
type T struct {
	pre string
	e   *Enum
	s   []*T
}

func setT[X any](p *X, v X)          { *p = v }
func appT[X any](p *[]X, v X)        { *p = append(*p, v) }
func swapT[X any](p, q *X)           { *p, *q = *q, *p }
func set(p **int32, v *int32)        { *p = v }
func two() (*int32, error)           { v := int32(22); return &v, nil }
func setP[P ~**int32](p P, v *int32) { *p = v }

type named **int32

type setter struct{ vp **int32 }

func (s setter) set(v *int32) { *s.vp = v }
func result(p **int32) (v *int32) {
	v = new(int32)
	*v = 9
	*p = v
	return
}
func ranged(p **int32, vs []*int32) {
	for _, v := range vs {
		*p = v
	}
}
func captured(p **int32, v *int32)  { func() { *p = v }() }
func values(p *[]word, v *T)        { *p = append(*p, word{unsafe.Pointer(v)}, word{}) }
func condition(p **int32, v *int32) { *p = func() *int32 { return v }() }
func race() {
	for i := 0; i < 200; i++ {
		t := &T{}
		var won, sum atomic.Int32
		var wg sync.WaitGroup
		shared := at(t)
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				e := Enum(g + 1)
				if atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(shared)), nil, unsafe.Pointer(&e)) {
					won.Add(1)
				}
				sum.Add(**at(t))
				_ = **shared
			}()
		}
		wg.Wait()
		if won.Load() != 1 || sum.Load() != 8*int32(*t.e) {
			fmt.Println("race", won.Load(), sum.Load(), *t.e)
			return
		}
	}
	fmt.Println("race right")
}

func at(t *T) **int32  { return (**int32)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.e))) }
func all(t *T) *[]word { return (*[]word)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.s))) }

func show(name string, t *T) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	if t.e == nil {
		fmt.Println(name, "nil", len(t.s))
	} else {
		fmt.Println(name, *t.e, len(t.s))
	}
}

func main() {
	a, b := int32(1), int32(2)
	t := &T{}
	setT(at(t), &a)
	show("generic", t)
	t = &T{}
	appT(all(t), word{unsafe.Pointer(t)})
	show("generic append", t)
	t = &T{}
	u := &T{}
	set(at(t), &a)
	swapT(at(t), at(u))
	show("generic swap", u)
	t = &T{}
	setP(at(t), &b)
	show("a type parameter pointer", t)
	t = &T{}
	var np named = at(t)
	*np = &b
	show("a named pointer", t)
	t = &T{}
	m := map[int]*int32{1: &b}
	var ok bool
	*at(t), ok = m[1]
	show("map comma ok", t)
	t = &T{}
	var x any = &b
	*at(t), ok = x.(*int32)
	show("assert comma ok", t)
	t = &T{}
	c := make(chan *int32, 2)
	c <- &a
	c <- &b
	*at(t), ok = <-c
	show("receive comma ok", t)
	t = &T{}
	*at(t) = <-c
	show("receive", t)
	t = &T{}
	var err error
	*at(t), err = two()
	show("two results", t)
	t = &T{}
	f := func(q **int32) { *q = &b }
	f(at(t))
	show("closure", t)
	t = &T{}
	func(q **int32) { *q = &a }(at(t))
	show("literal", t)
	t = &T{}
	e := Enum(5)
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(at(t))), unsafe.Pointer(&e))
	show("atomic", t)
	t = &T{}
	fmt.Println(atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(at(t))), nil, unsafe.Pointer(&e)))
	show("atomic cas", t)
	t = &T{}
	reflect.ValueOf(at(t)).Elem().Set(reflect.ValueOf(&a))
	show("reflect", t)
	t = &T{}
	h := struct{ p **int32 }{at(t)}
	*h.p = &b
	show("held in a field", t)
	t = &T{}
	arr := []**int32{at(t)}
	*arr[0] = &a
	show("held in a slice", t)
	t = &T{}
	defer func(p **int32) { *p = &a; show("deferred", t) }(at(t))
	for i := 0; i < 1; *at(t), i = &b, i+1 {
	}
	show("for post", t)
	if *at(t) = &a; ok {
		show("if init", t)
	}
	switch *at(t) = &b; {
	default:
		show("switch init", t)
	}
	_ = err
	t = &T{}
	setter{at(t)}.set(&a)
	show("a method", t)
	t = &T{}
	fmt.Println(result(at(t)) == (*int32)(t.e))
	show("a result", t)
	ranged(at(t), []*int32{&a, &b})
	show("ranged", t)
	captured(at(t), &a)
	show("captured", t)
	condition(at(t), &b)
	show("condition", t)
	t = &T{}
	values(all(t), t)
	show("values", t)
	fmt.Println(t.s[0] == t, t.s[1] == nil)
	old := atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(at(t))), unsafe.Pointer(&a))
	fmt.Println(old == nil, *(*int32)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(at(t))))))
	old = atomic.SwapPointer((*unsafe.Pointer)(unsafe.Pointer(at(t))), nil)
	fmt.Println(old == unsafe.Pointer(&a), t.e == nil, atomic.CompareAndSwapPointer((*unsafe.Pointer)(unsafe.Pointer(at(t))), unsafe.Pointer(&a), unsafe.Pointer(&b)))
	race()
}
