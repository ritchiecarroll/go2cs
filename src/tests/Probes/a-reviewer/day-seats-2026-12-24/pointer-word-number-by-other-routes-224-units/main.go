// The word of an unsafe.Pointer variable reached by a number that was not taken from its own address in one step:
// by arithmetic from the struct, the slice's first element or an array; from reflect; from a generic noescape; converted
// twice; kept in a variable or a []uintptr; with the struct copied or the slice grown after the number was taken. Two
// controls reach it with no number. Eight operations, each with and without a collection between.
// WU=<n> runs unit n alone; each unit ends with forced collections.
package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"sync/atomic"
	"unsafe"
)

type holder struct {
	pad int64
	up  unsafe.Pointer
	s   string
}

type arrays struct {
	pad int64
	arr [3]unsafe.Pointer
	s   string
}

func ne[T any](p *T) *T {
	x := uintptr(unsafe.Pointer(p))
	return (*T)(unsafe.Pointer(x ^ 0))
}

var sink any

var only, _ = strconv.Atoi(os.Getenv("WU"))

func churn() {
	for i := 0; i < 3; i++ {
		junk := make([][]byte, 0, 3000)
		for j := 0; j < 3000; j++ {
			junk = append(junk, make([]byte, 64+j%512))
		}
		runtime.GC()
		runtime.KeepAlive(junk)
	}
}

var unit int

func show(label string, f func() string) {
	unit++
	if only != 0 && only != unit {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%03d %s: PANIC %v\n", unit, label, r)
		}
	}()
	fmt.Printf("%03d %s: %s\n", unit, label, f())
}

// made is the word's address by one route, how the owner reads the variable, and what lies beside it.
type made struct {
	q      *unsafe.Pointer
	cur    func() unsafe.Pointer
	beside func() string
}

func inHolder(a *int64, reach func(h *holder) *unsafe.Pointer) made {
	h := &holder{pad: 7, up: unsafe.Pointer(a), s: "s"}
	return made{reach(h), func() unsafe.Pointer { return h.up }, func() string { return fmt.Sprint(h.pad, h.s) }}
}

var sources = []struct {
	name string
	mk   func(a *int64) made
}{
	{"struct plus Offsetof", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(h)) + unsafe.Offsetof(h.up)))
		})
	}},
	{"first element plus 8", func(a *int64) made {
		b := int64(6)
		xs := []unsafe.Pointer{unsafe.Pointer(&b), unsafe.Pointer(a), unsafe.Pointer(&b)}
		q := (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&xs[0])) + 8*1))
		return made{q, func() unsafe.Pointer { return xs[1] }, func() string { return fmt.Sprint(*(*int64)(xs[0]), *(*int64)(xs[2])) }}
	}},
	{"array in a struct plus 8", func(a *int64) made {
		b := int64(6)
		h := &arrays{pad: 7, s: "s"}
		h.arr = [3]unsafe.Pointer{unsafe.Pointer(&b), unsafe.Pointer(a), unsafe.Pointer(&b)}
		q := (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&h.arr)) + 8*1))
		return made{q, func() unsafe.Pointer { return h.arr[1] }, func() string { return fmt.Sprint(h.pad, h.s, *(*int64)(h.arr[0]), *(*int64)(h.arr[2])) }}
	}},
	{"reflect UnsafeAddr", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(reflect.ValueOf(h).Elem().Field(1).UnsafeAddr()))
		})
	}},
	{"reflect UnsafePointer", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			return (*unsafe.Pointer)(reflect.ValueOf(&h.up).UnsafePointer())
		})
	}},
	{"reflect Pointer", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(reflect.ValueOf(&h.up).Pointer()))
		})
	}},
	{"generic noescape", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer { return ne(&h.up) })
	}},
	{"converted twice", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(uintptr(unsafe.Pointer(&h.up))))))
		})
	}},
	{"number kept in a variable", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			n := uintptr(unsafe.Pointer(&h.up))
			sink = n
			return (*unsafe.Pointer)(unsafe.Pointer(n))
		})
	}},
	{"number kept in a slice", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			ns := []uintptr{0, uintptr(unsafe.Pointer(&h.up))}
			return (*unsafe.Pointer)(unsafe.Pointer(ns[1]))
		})
	}},
	{"struct copied after", func(a *int64) made {
		h := &holder{pad: 7, up: unsafe.Pointer(a), s: "s"}
		n := uintptr(unsafe.Pointer(&h.up))
		c := *h
		q := (*unsafe.Pointer)(unsafe.Pointer(n))
		return made{q, func() unsafe.Pointer { return h.up }, func() string { return fmt.Sprint(h.pad, h.s, c.up == unsafe.Pointer(a), c.pad, c.s) }}
	}},
	{"slice grown after", func(a *int64) made {
		b := int64(6)
		xs := make([]unsafe.Pointer, 3, 3)
		xs[0], xs[1], xs[2] = unsafe.Pointer(&b), unsafe.Pointer(a), unsafe.Pointer(&b)
		n := uintptr(unsafe.Pointer(&xs[1]))
		old := xs
		xs = append(xs, nil, nil, nil, nil, nil)
		q := (*unsafe.Pointer)(unsafe.Pointer(n))
		return made{q, func() unsafe.Pointer { return old[1] }, func() string {
			return fmt.Sprint(len(xs), xs[1] == unsafe.Pointer(a), *(*int64)(old[0]), *(*int64)(old[2]))
		}}
	}},
	{"unsafe.Add, no number", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer {
			return (*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(h), unsafe.Offsetof(h.up)))
		})
	}},
	{"its own address, no number", func(a *int64) made {
		return inHolder(a, func(h *holder) *unsafe.Pointer { return (*unsafe.Pointer)(unsafe.Pointer(&h.up)) })
	}},
}

var ops = []struct {
	name string
	do   func(m made, a, b *int64) string
}{
	{"load", func(m made, a, b *int64) string {
		w := *m.q
		churn()
		return fmt.Sprint(*(*int64)(w))
	}},
	{"atomic load", func(m made, a, b *int64) string {
		w := atomic.LoadPointer(m.q)
		churn()
		return fmt.Sprint(*(*int64)(w))
	}},
	{"store nil", func(m made, a, b *int64) string {
		*m.q = nil
		churn()
		return fmt.Sprint(m.cur() == nil)
	}},
	{"store number", func(m made, a, b *int64) string {
		*m.q = unsafe.Pointer(uintptr(1234))
		churn()
		return fmt.Sprint(uintptr(m.cur()))
	}},
	{"store pointer", func(m made, a, b *int64) string {
		*m.q = unsafe.Pointer(b)
		churn()
		return fmt.Sprint(*(*int64)(m.cur()))
	}},
	{"atomic store nil", func(m made, a, b *int64) string {
		atomic.StorePointer(m.q, nil)
		churn()
		return fmt.Sprint(m.cur() == nil)
	}},
	{"compare and swap to nil", func(m made, a, b *int64) string {
		ok := atomic.CompareAndSwapPointer(m.q, unsafe.Pointer(a), nil)
		churn()
		return fmt.Sprint(ok, m.cur() == nil)
	}},
	{"write through the loaded word", func(m made, a, b *int64) string {
		*(*int64)(*m.q) = 9
		churn()
		return fmt.Sprint(*a, *(*int64)(m.cur()))
	}},
}

func main() {
	for _, s := range sources {
		for _, op := range ops {
			for _, collected := range []bool{false, true} {
				label := s.name + ", " + op.name
				if collected {
					label += ", collected"
				}
				show(label, func() string {
					a, b := new(int64), new(int64)
					*a, *b = 5, 6
					m := s.mk(a)
					if collected {
						churn()
					}
					r := op.do(m, a, b)
					return r + " " + m.beside()
				})
			}
		}
	}
	if only != 0 {
		churn()
		fmt.Printf("%03d alive\n", only)
	}
}
