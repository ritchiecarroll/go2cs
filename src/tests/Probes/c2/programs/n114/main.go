package main

import (
	"fmt"
	"iter"
	"sync"
	"time"
	"unsafe"
)

type Size int
type handler func()
type D [4]int
type Msg = interface{ Message() string }
type mv struct{}

func (mv) Message() string { return "m" }

type C struct{}

func (C) Decode() {}

type Decoder interface{ Decode() }
type Two struct {
	C
	Decoder
}
type cache[K comparable, V any] struct {
	sync.RWMutex
	m map[K]V
}
type gt[E any] struct {
	time.Time
	e E
}
type Set[X any] struct{ x X }
type point struct{ n int }

func (p *point) Show() { fmt.Print("show", p.n, " ") }

type outer struct{ *point }

var log []string

func g() (int, int)                { log = append(log, "g"); return 1, 2 }
func g2() (int, int)               { log = append(log, "g2"); return 1, 2 }
func h() int                       { log = append(log, "h"); return 0 }
func ff(a, b int) int              { return a + b }
func kk(a, b int) int              { return a + b }
func swap(a, b *int)               { (*a), (*b) = (*b), (*a) }
func hold[E any](v E) any          { return &struct{ X E }{v} }
func ask[E any](a any) bool        { _, ok := a.(*struct{ X E }); return ok }
func el[T [4]byte | [8]byte](d *T) { p := &(*d)[0]; *p = 9 }
func isT[P fmt.Stringer](v any) bool {
	_, ok := v.(P)
	if !ok {
		return false
	}
	return true
}

type sp struct{}

func (*sp) String() string { return "sp" }

func tx(l *[]string) iter.Seq[int] {
	return func(yield func(int) bool) {
		defer func() {
			if p := recover(); p != nil {
				*l = append(*l, "rollback")
				panic(p)
			}
		}()
		yield(1)
		*l = append(*l, "commit")
	}
}
func rec1(f handler) (r string) {
	defer func() {
		if x := recover(); x != nil {
			r = "went on"
		}
	}()
	func() { defer f(); panic("boom") }()
	return "recovered"
}

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	try("210", func() any { return fmt.Sprintf("%T", any(Size(1)<<40|1)) })
	try("088", func() any { return rec1(func() { recover() }) })
	try("113", func() any {
		var l []string
		func() {
			defer func() { recover() }()
			for range tx(&l) {
				panic("x")
			}
		}()
		return l
	})
	try("167", func() any {
		s, age, member := "", 3, true
		switch {
		case age < 6:
			s += "free"
		case member:
			s += "gift "
			fallthrough
		case age < 18:
			s += "half"
		case age < 200:
			s += "full"
		}
		return s
	})
	try("257", func() any { _ = fmt.Sprintln(kk(h(), ff(g())), ff(g2())); return log })
	try("271", func() any {
		var v any = mv{}
		switch v.(type) {
		case Msg:
			return true
		}
		return false
	})
	try("280", func() any { return isT[*sp](&sp{}) })
	try("315", func() any { return ask[int](hold(1)) })
	try("406", func() any {
		a, b, tag := true, false, false
		switch tag {
		case a && b:
			return "taken"
		}
		return "skipped"
	})
	try("416", func() any {
		x := 1
		next := func() int { x++; return x }
		var y int
		x, y = next(), next()
		return fmt.Sprint(x, y)
	})
	try("431", func() any { a, b := 1, 2; swap(&a, &b); return fmt.Sprint(a, b) })
	try("437", func() any {
		x := 1
		r := func() int { x := func() int { x = 5; return 2 }(); return x }()
		return fmt.Sprint(x, r)
	})
	try("443", func() any {
		var fs []func() int
		i := 0
	again:
		v := i
		fs = append(fs, func() int { return v })
		i++
		if i < 3 {
			goto again
		}
		return fmt.Sprint(fs[0](), fs[1](), fs[2]())
	})
	try("469", func() any {
		o := outer{&point{1}}
		other := &point{2}
		f := o.Show
		o.point = other
		f()
		return ""
	})
	try("490", func() any {
		s := ""
		func() { defer func() { recover() }(); var c fmt.Stringer; defer c.String(); s = "ran on" }()
		return s
	})
	try("512", func() any { var c cache[string, int]; _, ok := any(&c).(sync.Locker); return ok })
	try("512b", func() any { return fmt.Sprint(gt[int]{Time: time.Unix(0, 0).UTC()}) })
	try("539", func() any { _, ok := any(Two{}).(Decoder); return ok })
	try("602", func() any { var v any = Set[any]{}; _, ok := v.(Set[interface{}]); return ok })
	try("607", func() any { d := [4]byte{}; el(&d); return d })
	try("955", func() any { var k [32]byte; v := (*[16]byte)(unsafe.Pointer(&k)); return len(v[:]) })
	try("967", func() any {
		b := []byte{1, 2}
		s := unsafe.Slice((*int8)(unsafe.Pointer(&b[0])), 2)
		s[0] = 7
		return b
	})
	try("979", func() any { s := []int{1, 2, 3}; w := (*[2]int)(s[1:]); return *(*int)(unsafe.Pointer(w)) })
	try("1007", func() any { var m map[int]int; return *(*unsafe.Pointer)(unsafe.Pointer(&m)) == nil })
	try("1108", func() any {
		type Handle uintptr
		p := new(int)
		h := Handle(uintptr(unsafe.Pointer(p)))
		return *(*unsafe.Pointer)(unsafe.Pointer(&h)) == unsafe.Pointer(p)
	})
	try("377", func() any {
		x := [][2]int{2: {1, 1}}
		c := make(chan [2]int)
		close(c)
		return fmt.Sprint(len(x[0]), len(<-c))
	})
	try("139", func() any { return D{} == D{} })
}
