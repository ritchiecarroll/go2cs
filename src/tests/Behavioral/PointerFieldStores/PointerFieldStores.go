// PointerFieldStores: every way to store through a pointer field read as a pointer of another type, `(**int32)(p)` over a
// *Enum field and `(*[]word)(p)` over a []*T field (PointerFieldWords has the reads). Each form reaches the field, as in Go,
// or go2cs refuses it by name; none is lost in silence.
package main

import (
	"fmt"
	"strings"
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

// pin runs a form go2cs refuses by name, where Go does it: "ok" for Go's result and for that refusal, so that a store lost
// in silence, or another failure, changes the output.
func pin(name, refusal string, works func() bool) {
	defer func() {
		if r := recover(); r != nil {
			if strings.Contains(fmt.Sprint(r), refusal) {
				fmt.Println(name, "ok")
			} else {
				fmt.Println(name, "PANIC", r)
			}
		}
	}()
	if works() {
		fmt.Println(name, "ok")
	} else {
		fmt.Println(name, "WRONG")
	}
}

type kinds struct {
	ints []int
	str  string
	any  any
}

func refusals() {
	const lost, alone = "cannot reach the variable", "cannot be stored alone"
	a, b := int32(1), int32(2)
	pin("generic", lost, func() bool { t := &T{}; vp := at(t); setT(vp, &a); return *vp != nil && t.e != nil })
	pin("generic zero", lost, func() bool { e := Enum(1); t := &T{e: &e}; vp := at(t); setT(vp, nil); return *vp == nil && t.e == nil })
	pin("generic swap", lost, func() bool {
		t, u := &T{}, &T{}
		*at(t) = &a
		vp, wp := at(t), at(u)
		swapT(vp, wp)
		return *vp == nil && **wp == 1 && t.e == nil
	})
	pin("generic append", lost, func() bool { t := &T{}; sp := all(t); appT(sp, word{}); return len(*sp) == 1 && len(t.s) == 1 })
	pin("a type parameter pointer", lost, func() bool { t := &T{}; vp := at(t); setP(vp, &a); return *vp != nil && t.e != nil })
	pin("a range target", lost, func() bool {
		t := &T{}
		vp := at(t)
		for _, *vp = range []*int32{&a, &b} {
		}
		return **vp == 2 && *t.e == 2
	})
	pin("an element", "was stored through it", func() bool {
		t := &T{s: []*T{nil}}
		(*all(t))[0] = word{unsafe.Pointer(t)}
		return len(*all(t)) == 1 && t.s[0] == t
	})
	pin("a pointer of another type", "is not a pointer to a", func() bool { t := &T{}; *all(t) = []word{{unsafe.Pointer(&a)}}; return len(t.s) == 1 })
	k := &kinds{ints: []int{1, 2}, str: "ab", any: &a}
	at := func(offset uintptr) *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(k), offset)) }
	c := []byte("cd")
	pin("the word of a slice", alone, func() bool { *at(unsafe.Offsetof(k.ints)) = unsafe.Pointer(&[]int{3, 4}[0]); return k.ints[0] == 3 })
	pin("the word of a string", alone, func() bool { *at(unsafe.Offsetof(k.str)) = unsafe.Pointer(&c[0]); return k.str == "cd" })
	pin("the word of an interface", "can be compared and not read", func() bool { _ = *(*uintptr)(*at(unsafe.Offsetof(k.any))); return true })
	pin("the second word of an interface", "with no address", func() bool { return *at(unsafe.Offsetof(k.any) + 8) == unsafe.Pointer(&a) })
	pin("an interface's word stored", alone, func() bool { *at(unsafe.Offsetof(k.any)) = nil; return k.any == nil })
}

func main() {
	defer refusals()
	a, b := int32(1), int32(2)
	t := &T{}
	*at(t) = &a
	show("a call", t)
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
