package main

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

type holder struct {
	pad int64
	up  unsafe.Pointer
	arr [3]unsafe.Pointer
	s   string
}

type nums struct {
	a, b uintptr
	c    [4]uint32
	d    uintptr
}

func ne[T any](p *T) *T { x := uintptr(unsafe.Pointer(p)); return (*T)(unsafe.Pointer(x ^ 0)) }

var tally = map[string]int{}

func class(e any) string {
	s := fmt.Sprint(e)
	if len(s) > 70 {
		s = s[:70]
	}
	return "PANIC " + s
}

func cell(way string, mk func() (unsafe.Pointer, func() unsafe.Pointer, any)) {
	for _, gc := range []bool{false, true} {
		for op := range 8 {
			r := ""
			func() {
				defer func() {
					if e := recover(); e != nil {
						r = class(e)
					}
				}()
				p, cur, keep := mk()
				if gc {
					runtime.GC()
					runtime.GC()
				}
				old := cur()
				n := new(int64)
				*n = 12
				ok := true
				switch op {
				case 0:
					ok = *(*unsafe.Pointer)(p) == old
				case 1:
					ok = atomic.LoadPointer((*unsafe.Pointer)(p)) == old
				case 2:
					*(*unsafe.Pointer)(p) = nil
					ok = cur() == nil
				case 3:
					*(*unsafe.Pointer)(p) = unsafe.Pointer(uintptr(1234))
					ok = uintptr(cur()) == 1234
				case 4:
					*(*unsafe.Pointer)(p) = unsafe.Pointer(n)
					ok = cur() == unsafe.Pointer(n) && *(*int64)(cur()) == 12
				case 5:
					atomic.StorePointer((*unsafe.Pointer)(p), nil)
					ok = cur() == nil
				case 6:
					ok = atomic.CompareAndSwapPointer((*unsafe.Pointer)(p), old, nil) && cur() == nil
				case 7:
					*(*int64)(*(*unsafe.Pointer)(p)) = 9
					ok = *(*int64)(cur()) == 9
				}
				runtime.GC()
				runtime.KeepAlive(keep)
				if ok {
					r = "right"
				} else {
					r = "WRONG"
				}
			}()
			tally[way+": "+r]++
		}
	}
}

func h0() (*holder, *int64) {
	a := new(int64)
	*a = 5
	h := &holder{pad: 7, up: unsafe.Pointer(a), s: "s"}
	h.arr[1] = unsafe.Pointer(a)
	return h, a
}

func ways() {
	field := func(f func(h *holder) unsafe.Pointer) func() (unsafe.Pointer, func() unsafe.Pointer, any) {
		return func() (unsafe.Pointer, func() unsafe.Pointer, any) {
			h, _ := h0()
			return f(h), func() unsafe.Pointer { return h.up }, h
		}
	}
	cell("00 address", field(func(h *holder) unsafe.Pointer { return unsafe.Pointer(&h.up) }))
	cell("00 unsafe.Add", field(func(h *holder) unsafe.Pointer { return unsafe.Add(unsafe.Pointer(h), unsafe.Offsetof(h.up)) }))
	cell("01 offsetof", field(func(h *holder) unsafe.Pointer {
		return unsafe.Pointer(uintptr(unsafe.Pointer(h)) + unsafe.Offsetof(h.up))
	}))
	cell("02 element", func() (unsafe.Pointer, func() unsafe.Pointer, any) {
		_, a := h0()
		xs := []unsafe.Pointer{unsafe.Pointer(a), unsafe.Pointer(a), nil}
		return unsafe.Pointer(uintptr(unsafe.Pointer(&xs[0])) + 8*1), func() unsafe.Pointer { return xs[1] }, xs
	})
	cell("03 array field", func() (unsafe.Pointer, func() unsafe.Pointer, any) {
		h, _ := h0()
		return unsafe.Pointer(uintptr(unsafe.Pointer(&h.arr)) + 8*1), func() unsafe.Pointer { return h.arr[1] }, h
	})
	cell("04 UnsafeAddr", field(func(h *holder) unsafe.Pointer {
		return unsafe.Pointer(reflect.ValueOf(h).Elem().Field(1).UnsafeAddr())
	}))
	cell("05 UnsafePointer", field(func(h *holder) unsafe.Pointer { return reflect.ValueOf(&h.up).UnsafePointer() }))
	cell("06 Pointer", field(func(h *holder) unsafe.Pointer { return unsafe.Pointer(reflect.ValueOf(&h.up).Pointer()) }))
	cell("07 generic noescape", field(func(h *holder) unsafe.Pointer { return unsafe.Pointer(ne(&h.up)) }))
	cell("08 twice", field(func(h *holder) unsafe.Pointer {
		return unsafe.Pointer(uintptr(unsafe.Pointer(uintptr(unsafe.Pointer(&h.up)))))
	}))
	cell("09 variable", field(func(h *holder) unsafe.Pointer { n := uintptr(unsafe.Pointer(&h.up)); return unsafe.Pointer(n) }))
	cell("10 slice", field(func(h *holder) unsafe.Pointer {
		n := []uintptr{0, uintptr(unsafe.Pointer(&h.up))}
		return unsafe.Pointer(n[1])
	}))
	cell("11 copied", field(func(h *holder) unsafe.Pointer {
		n := uintptr(unsafe.Pointer(&h.up))
		c := *h
		runtime.KeepAlive(&c)
		return unsafe.Pointer(n)
	}))
	cell("12 grown", func() (unsafe.Pointer, func() unsafe.Pointer, any) {
		_, a := h0()
		xs := []unsafe.Pointer{unsafe.Pointer(a), unsafe.Pointer(a)}
		n := uintptr(unsafe.Pointer(&xs[1]))
		old := xs
		xs = append(xs, nil, nil, nil)
		return unsafe.Pointer(n), func() unsafe.Pointer { return old[1] }, old
	})
}

var sink uintptr
var arena = make([]byte, 1<<16)
var mapped []byte

//go:noinline
func dirty(n int) {
	x := new(int64)
	for range n {
		h := &holder{up: unsafe.Pointer(x)}
		sink += uintptr(unsafe.Pointer(&h.up))
		p := new(unsafe.Pointer)
		sink += uintptr(unsafe.Pointer(p))
		xs := make([]unsafe.Pointer, 5)
		sink += uintptr(unsafe.Pointer(&xs[2]))
	}
}

func fresh(base, mbase uintptr, i int) string {
	bad := ""
	chk := func(name string, f func() bool) {
		defer func() {
			if e := recover(); e != nil {
				bad += name + " " + class(e) + "; "
			}
		}()
		if !f() {
			bad += name + " WRONG; "
		}
	}
	v := uintptr(i*8 + 1000)
	chk("int64 elem", func() bool {
		s := make([]int64, 20)
		s[3] = int64(v)
		return *(*int64)(unsafe.Pointer(uintptr(unsafe.Pointer(&s[0])) + 24)) == int64(v)
	})
	chk("uintptr elem", func() bool {
		s := make([]uintptr, 20)
		s[3] = v
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&s[0])) + 24))) == v
	})
	chk("uintptr elem kept", func() bool {
		s := make([]uintptr, 20)
		s[3] = v
		n := uintptr(unsafe.Pointer(&s[0]))
		n += 24
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(n))) == v
	})
	chk("atomic", func() bool {
		s := make([]uintptr, 20)
		s[3] = v
		return uintptr(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&s[3])))) == v
	})
	chk("atomic number", func() bool {
		s := make([]uintptr, 20)
		s[3] = v
		q := (*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&s[3]))))
		return uintptr(atomic.SwapPointer(q, unsafe.Pointer(uintptr(16)))) == v && s[3] == 16 &&
			atomic.CompareAndSwapPointer(q, unsafe.Pointer(uintptr(16)), nil) && s[3] == 0
	})
	chk("arena", func() bool {
		off := uintptr(i%8000) * 8
		*(*uintptr)(unsafe.Pointer(base + off)) = v
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(base + off))) == v
	})
	chk("arena store", func() bool {
		off := uintptr(i%8000) * 8
		*(*unsafe.Pointer)(unsafe.Pointer(base + off)) = unsafe.Pointer(v + 8)
		return *(*uintptr)(unsafe.Pointer(&arena[off])) == v+8
	})
	chk("mapped", func() bool {
		off := uintptr(i%500) * 8
		*(*unsafe.Pointer)(unsafe.Pointer(mbase + off)) = unsafe.Pointer(v + 8)
		return *(*uintptr)(unsafe.Pointer(&mapped[off])) == v+8 && uintptr(*(*unsafe.Pointer)(unsafe.Pointer(mbase + off))) == v+8
	})
	chk("byte", func() bool {
		b := make([]byte, 64)
		b[9] = byte(i)
		return *(*byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&b[0])) + 9)) == byte(i)
	})
	chk("field", func() bool {
		n := &nums{b: v, d: 4}
		return *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(n)) + unsafe.Offsetof(n.b))) == v
	})
	chk("field word", func() bool {
		n := &nums{b: v, d: 4}
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&n.b))))) == v
	})
	chk("variable word", func() bool {
		n := new(uintptr)
		*n = v
		return uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(n))))) == v
	})
	return bad
}

func press(name string, rounds, each int) {
	bads := map[string]int{}
	var pinner runtime.Pinner
	pinner.Pin(&arena[0])
	defer pinner.Unpin()
	base := uintptr(unsafe.Pointer(&arena[0]))
	mbase := uintptr(unsafe.Pointer(&mapped[0]))
	for r := range rounds {
		dirty(200)
		runtime.GC()
		runtime.GC()
		for i := range each {
			for _, b := range strings.Split(fresh(base, mbase, r*each+i), "; ") {
				if b != "" {
					bads[b]++
				}
			}
		}
	}
	fmt.Println(name, len(bads), bads)
}

func main() {
	mapped, _ = syscall.Mmap(-1, 0, 1<<14, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if len(os.Args) == 1 || os.Args[1] == "ways" {
		ways()
		var keys []string
		for k := range tally {
			keys = append(keys, k)
		}
		for i := range keys {
			for j := i + 1; j < len(keys); j++ {
				if keys[j] < keys[i] {
					keys[i], keys[j] = keys[j], keys[i]
				}
			}
		}
		for _, k := range keys {
			fmt.Println(k, tally[k])
		}
	}
	if len(os.Args) == 1 || os.Args[1] == "press" {
		press("stay", 100, 64)
	}
	if len(os.Args) == 1 || os.Args[1] == "threads" {
		var wg sync.WaitGroup
		var mu sync.Mutex
		all := map[string]int{}
		for g := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				base := uintptr(unsafe.Pointer(&arena[0])) + uintptr(g*8192)
				_ = base
				for i := range 3000 {
					dirty(1)
					func() {
						defer func() {
							if e := recover(); e != nil {
								mu.Lock()
								all[class(e)]++
								mu.Unlock()
							}
						}()
						s := make([]uintptr, 20)
						s[3] = uintptr(i)
						n := &nums{b: uintptr(i)}
						if uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&s[0])) + 24))) != uintptr(i) ||
							uintptr(*(*unsafe.Pointer)(unsafe.Pointer(uintptr(unsafe.Pointer(&n.b))))) != uintptr(i) {
							mu.Lock()
							all["WRONG"]++
							mu.Unlock()
						}
					}()
				}
			}()
		}
		wg.Wait()
		fmt.Println("threads", len(all), all)
	}
}
