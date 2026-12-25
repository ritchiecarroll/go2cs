// A PLAIN word (a uintptr in a slice, in a struct of numbers, in a struct that also holds a pointer, in a global array;
// eight bytes of a buffer) read and written as an unsafe.Pointer and as a uintptr through a number that comes about in
// different places: the address round trip in one expression, reflect, a slice header, unsafe.SliceData, arithmetic, a
// number out of sync/atomic, a method value, noescape. The number is made anew for every access, as Go's rules ask.
// "after a collection" takes a number first, collects, and then does the access with a fresh number.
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

type plain struct{ a, b, c uintptr }

type holder struct {
	pad uintptr
	up  unsafe.Pointer
	s   string
}

type owner struct{ ws []uintptr }

func (o *owner) addr() uintptr { return uintptr(unsafe.Pointer(&o.ws[1])) }

var garr [4]uintptr

//go:nosplit
func noescape(p unsafe.Pointer) unsafe.Pointer {
	x := uintptr(p)
	return unsafe.Pointer(x ^ 0)
}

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

// made is how to get the word's address through a number, how the owner reads the word, and what lies beside it.
type made struct {
	p      func() unsafe.Pointer
	cur    func() uintptr
	beside func() string
}

func inSlice(reach func(ws []uintptr) func() unsafe.Pointer) made {
	ws := []uintptr{10, 11, 12}
	return made{reach(ws), func() uintptr { return ws[1] }, func() string { return fmt.Sprint(ws[0], ws[2]) }}
}

func inPlain(reach func(p *plain) func() unsafe.Pointer) made {
	p := &plain{10, 11, 12}
	return made{reach(p), func() uintptr { return p.b }, func() string { return fmt.Sprint(p.a, p.c) }}
}

func inHolder(reach func(h *holder) func() unsafe.Pointer) made {
	v := new(int64)
	*v = 5
	h := &holder{pad: 11, up: unsafe.Pointer(v), s: "s"}
	return made{reach(h), func() uintptr { return h.pad }, func() string { return fmt.Sprint(*(*int64)(h.up), h.s) }}
}

var sources = []struct {
	name string
	mk   func() made
}{
	{"slice element, round trip", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&ws[1]))) }
		})
	}},
	{"slice element, reflect Pointer", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(reflect.ValueOf(&ws[1]).Pointer()) }
		})
	}},
	{"slice element, reflect UnsafeAddr", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(reflect.ValueOf(ws).Index(1).UnsafeAddr()) }
		})
	}},
	{"slice element, reflect UnsafePointer", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return reflect.ValueOf(&ws[1]).UnsafePointer() }
		})
	}},
	{"slice element, SliceHeader Data plus 8", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer((*reflect.SliceHeader)(unsafe.Pointer(&ws)).Data + 8) }
		})
	}},
	{"slice element, SliceData plus 8", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.SliceData(ws))) + 8) }
		})
	}},
	{"slice element, first plus 8", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&ws[0])) + 8) }
		})
	}},
	{"slice element, number out of atomic", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer {
				var n uintptr
				atomic.StoreUintptr(&n, uintptr(unsafe.Pointer(&ws[1])))
				return unsafe.Pointer(atomic.LoadUintptr(&n))
			}
		})
	}},
	{"slice element, number from a method value", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			o := &owner{ws}
			f := o.addr
			return func() unsafe.Pointer { return unsafe.Pointer(f()) }
		})
	}},
	{"slice element, noescape", func() made {
		return inSlice(func(ws []uintptr) func() unsafe.Pointer {
			return func() unsafe.Pointer { return noescape(unsafe.Pointer(&ws[1])) }
		})
	}},
	{"field of a struct of numbers, round trip", func() made {
		return inPlain(func(p *plain) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&p.b))) }
		})
	}},
	{"field of a struct of numbers, Offsetof", func() made {
		return inPlain(func(p *plain) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(p)) + unsafe.Offsetof(p.b)) }
		})
	}},
	{"field of a struct of numbers, reflect UnsafeAddr", func() made {
		return inPlain(func(p *plain) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(reflect.ValueOf(p).Elem().Field(1).UnsafeAddr()) }
		})
	}},
	{"number field beside a pointer field, round trip", func() made {
		return inHolder(func(h *holder) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&h.pad))) }
		})
	}},
	{"number field beside a pointer field, Offsetof", func() made {
		return inHolder(func(h *holder) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(h)) + unsafe.Offsetof(h.pad)) }
		})
	}},
	{"number field beside a pointer field, reflect UnsafeAddr", func() made {
		return inHolder(func(h *holder) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(reflect.ValueOf(h).Elem().Field(0).UnsafeAddr()) }
		})
	}},
	{"number field beside a pointer field, noescape", func() made {
		return inHolder(func(h *holder) func() unsafe.Pointer {
			return func() unsafe.Pointer { return noescape(unsafe.Pointer(&h.pad)) }
		})
	}},
	{"number field beside a pointer field, from the pointer field minus 8", func() made {
		return inHolder(func(h *holder) func() unsafe.Pointer {
			return func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&h.up)) - 8) }
		})
	}},
	{"eight bytes of a buffer, round trip", func() made {
		buf := make([]byte, 32)
		buf[8] = 11
		return made{func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&buf[8]))) },
			func() uintptr { return uintptr(buf[8]) | uintptr(buf[9])<<8 }, func() string { return fmt.Sprint(buf[7], buf[16]) }}
	}},
	{"eight bytes of a buffer, first plus 8", func() made {
		buf := make([]byte, 32)
		buf[8] = 11
		return made{func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&buf[0])) + 8) },
			func() uintptr { return uintptr(buf[8]) | uintptr(buf[9])<<8 }, func() string { return fmt.Sprint(buf[7], buf[16]) }}
	}},
	{"global array element, round trip", func() made {
		garr = [4]uintptr{10, 11, 12, 13}
		return made{func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&garr[1]))) },
			func() uintptr { return garr[1] }, func() string { return fmt.Sprint(garr[0], garr[2]) }}
	}},
	{"global array element, array plus 8", func() made {
		garr = [4]uintptr{10, 11, 12, 13}
		return made{func() unsafe.Pointer { return unsafe.Pointer(uintptr(unsafe.Pointer(&garr)) + 8) },
			func() uintptr { return garr[1] }, func() string { return fmt.Sprint(garr[0], garr[2]) }}
	}},
}

var ops = []struct {
	name string
	do   func(m made) string
}{
	{"load", func(m made) string { return fmt.Sprint(uintptr(*(*unsafe.Pointer)(m.p()))) }},
	{"atomic load", func(m made) string { return fmt.Sprint(uintptr(atomic.LoadPointer((*unsafe.Pointer)(m.p())))) }},
	{"store", func(m made) string {
		*(*unsafe.Pointer)(m.p()) = unsafe.Pointer(uintptr(22))
		churn()
		return fmt.Sprint(m.cur())
	}},
	{"atomic store", func(m made) string {
		atomic.StorePointer((*unsafe.Pointer)(m.p()), unsafe.Pointer(uintptr(22)))
		churn()
		return fmt.Sprint(m.cur())
	}},
	{"swap", func(m made) string {
		old := atomic.SwapPointer((*unsafe.Pointer)(m.p()), unsafe.Pointer(uintptr(22)))
		churn()
		return fmt.Sprint(uintptr(old), m.cur())
	}},
	{"compare and swap", func(m made) string {
		ok := atomic.CompareAndSwapPointer((*unsafe.Pointer)(m.p()), unsafe.Pointer(uintptr(11)), unsafe.Pointer(uintptr(22)))
		churn()
		return fmt.Sprint(ok, m.cur())
	}},
	{"load as uintptr", func(m made) string { return fmt.Sprint(*(*uintptr)(m.p())) }},
	{"store as uintptr", func(m made) string {
		*(*uintptr)(m.p()) = 22
		churn()
		return fmt.Sprint(m.cur())
	}},
}

func main() {
	for _, s := range sources {
		for _, op := range ops {
			for _, collected := range []bool{false, true} {
				label := s.name + ", " + op.name
				if collected {
					label += ", after a collection"
				}
				show(label, func() string {
					m := s.mk()
					if collected {
						sink = uintptr(m.p())
						churn()
					}
					r := op.do(m)
					return r + " " + m.beside()
				})
			}
		}
	}
	// The bytes of a string, which only reads may touch.
	str := string([]byte{1, 2, 0, 0, 0, 0, 0, 0, 3, 4, 0, 0, 0, 0, 0, 0})
	show("string bytes, StringData round trip, load", func() string {
		return fmt.Sprint(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.StringData(str)))))))
	})
	show("string bytes, StringData plus 8, load", func() string {
		return fmt.Sprint(uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(unsafe.StringData(str))) + 8))))
	})
	show("string bytes, StringHeader Data, load", func() string {
		return fmt.Sprint(uintptr(*(*unsafe.Pointer)(unsafe.Pointer((*reflect.StringHeader)(unsafe.Pointer(&str)).Data))))
	})
	show("string bytes, StringHeader Data plus 8, load as uintptr", func() string {
		return fmt.Sprint(*(*uintptr)(unsafe.Pointer((*reflect.StringHeader)(unsafe.Pointer(&str)).Data + 8)))
	})
	if only != 0 {
		churn()
		fmt.Printf("%03d alive\n", only)
	}
}

var sink uintptr
