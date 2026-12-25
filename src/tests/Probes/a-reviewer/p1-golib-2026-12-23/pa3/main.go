// &d[i] through a pointer to a very long array over memory no Go value owns, at four bases: which of the base's
// alignment and an earlier use of the base decides the result. One line a unit.
package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const maxMap = 0xFFFFFFFFFFFF

type page struct {
	id       uint64
	flags    uint16
	count    uint16
	overflow uint32
}

var (
	k32          = syscall.NewLazyDLL("kernel32.dll")
	virtualAlloc = k32.NewProc("VirtualAlloc")
)

func show(id string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s panic %v\n", id, r)
		}
	}()
	fmt.Printf("%s %s\n", id, f())
}

func alloc(want uintptr) uintptr {
	base, _, _ := virtualAlloc.Call(want, 1<<16, 0x3000, 4)
	if base != want {
		panic(fmt.Sprintf("no memory at %x", want))
	}
	return base
}

// elem is bbolt's db.page: the address of an element of the long array, as a page.
func elem(base uintptr, i int) *page {
	d := (*[maxMap]byte)(unsafe.Pointer(base))
	return (*page)(unsafe.Pointer(&d[i]))
}

func main() {
	show("a1 4GiB base, first use", func() string {
		base := alloc(0x610000000000)
		p := elem(base, 0x40)
		p.id = 11
		return fmt.Sprint(p.id, *(*byte)(unsafe.Pointer(base + 0x40)))
	})
	show("a2 the same base again, element 0 then 4096", func() string {
		base := uintptr(0x610000000000)
		p0, p1 := elem(base, 0), elem(base, 4096)
		p0.id, p1.id = 1, 2
		return fmt.Sprint(elem(base, 0).id, elem(base, 4096).id, elem(base, 0x40).id)
	})
	show("b1 4GiB base after %p of the base", func() string {
		base := alloc(0x620000000000)
		s := fmt.Sprintf("%p", unsafe.Pointer(base))
		p := elem(base, 0x40)
		p.id = 12
		return fmt.Sprint(s, " ", p.id)
	})
	show("c1 4GiB base after a store through base+0x40", func() string {
		base := alloc(0x630000000000)
		*(*uint64)(unsafe.Pointer(base + 0x40)) = 13
		p := elem(base, 0x40)
		return fmt.Sprint(p.id)
	})
	show("c2 4GiB base after a page at the base itself", func() string {
		base := alloc(0x640000000000)
		(*page)(unsafe.Pointer(base)).id = 14
		p := elem(base, 0x40)
		p.id = 15
		return fmt.Sprint(elem(base, 0).id, p.id)
	})
	show("d1 a base that is no multiple of 4 GiB, after %p of the base", func() string {
		base := alloc(0x650000010000)
		s := fmt.Sprintf("%p", unsafe.Pointer(base))
		p := elem(base, 0x40)
		p.id = 16
		return fmt.Sprint(s, " ", p.id)
	})
	show("d2 that base after a page at the base itself", func() string {
		base := uintptr(0x650000010000)
		(*page)(unsafe.Pointer(base)).id = 17
		p := elem(base, 0x80)
		p.id = 18
		return fmt.Sprint(elem(base, 0).id, p.id, elem(base, 0x40).id)
	})
	show("e1 4GiB base, the long array pointer kept in a struct (db.data)", func() string {
		base := alloc(0x660000000000)
		db := struct{ data *[maxMap]byte }{(*[maxMap]byte)(unsafe.Pointer(base))}
		m := (*page)(unsafe.Pointer(&db.data[0]))
		m.id = 19
		q := (*page)(unsafe.Pointer(&db.data[8192]))
		q.id = 20
		return fmt.Sprint((*page)(unsafe.Pointer(&db.data[0])).id, q.id, db.data[8192])
	})
	fmt.Println("done")
}
