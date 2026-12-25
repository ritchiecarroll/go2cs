// Memory that no Go value owns, on Windows: a mapped view read through a pointer to an array far longer than the view
// (bbolt's db.data), and memory at a base that is a multiple of 4 GiB. One line a unit.
package main

import (
	"fmt"
	"reflect"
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

func show(id int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%02d panic %v\n", id, r)
		}
	}()
	fmt.Printf("%02d %s\n", id, f())
}

func main() {
	const size = 1 << 16
	h, err := syscall.CreateFileMapping(syscall.InvalidHandle, nil, syscall.PAGE_READWRITE, 0, size, nil)
	if err != nil {
		fmt.Println("no mapping", err)
		return
	}
	addr, err := syscall.MapViewOfFile(h, syscall.FILE_MAP_WRITE, 0, 0, size)
	if err != nil {
		fmt.Println("no view", err)
		return
	}
	data := (*[maxMap]byte)(unsafe.Pointer(addr))
	show(1, func() string {
		p := (*page)(unsafe.Pointer(&data[4096]))
		p.id, p.count = 0x0807060504030201, 2
		return fmt.Sprint(data[4096], data[4103], data[4096+10])
	})
	show(2, func() string {
		b := data[8192:8200:8200]
		copy(b, "mapped!!")
		q := (*page)(unsafe.Pointer(&data[8192]))
		return fmt.Sprintf("%x %d %d", q.id, len(b), cap(b))
	})
	show(3, func() string {
		e := &data[size-1]
		*e = 77
		return fmt.Sprint(data[size-1], *(*byte)(unsafe.Pointer(addr + size - 1)))
	})
	show(4, func() string {
		var u64 uint64 = 4097
		var i32 int32 = 4098
		return fmt.Sprint(data[u64], data[i32], *(&data[u64]))
	})
	show(5, func() string {
		return fmt.Sprint(&data[5] == &data[5], &data[5] == &data[6], uintptr(unsafe.Pointer(&data[6]))-addr)
	})
	show(6, func() string {
		p := (*page)(unsafe.Pointer(&data[0]))
		p.flags = 0x10
		m := (*[4]uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + 16))
		m[0], m[3] = 0xED0CDAED, 7
		return fmt.Sprint(data[8], data[16], data[19], data[28], m[3])
	})
	show(7, func() string {
		n := 0
		for i := 0; i < size; i += 4096 {
			pg := (*page)(unsafe.Pointer(&data[i]))
			pg.overflow = uint32(i / 4096)
			n += int(pg.overflow)
		}
		last := (*page)(unsafe.Pointer(&data[size-4096]))
		return fmt.Sprint(n, last.overflow)
	})
	show(8, func() string {
		s := data[100:104]
		s[0] = 9
		t := unsafe.Slice(&data[100], 4)
		t[1] = 8
		return fmt.Sprint(data[100], data[101], len(s), len(t))
	})
	fmt.Println("view unmapped:", syscall.UnmapViewOfFile(addr) == nil, syscall.CloseHandle(h) == nil)

	const want = 0x610000000000
	base, _, _ := virtualAlloc.Call(want, size, 0x3000, 4)
	if base != want {
		fmt.Println("no memory at the 4 GiB base")
		return
	}
	show(11, func() string {
		s := fmt.Sprintf("%p", unsafe.Pointer(base))
		w := (*uint64)(unsafe.Pointer(base + 0x40))
		*w = 99
		return fmt.Sprint(s, *w, *(*uint64)(unsafe.Pointer(base + 0x40)))
	})
	show(12, func() string {
		d := (*[maxMap]byte)(unsafe.Pointer(base))
		pg := (*page)(unsafe.Pointer(&d[0x40]))
		return fmt.Sprint(pg.id, d[0x40])
	})
	show(13, func() string {
		pp := (*page)(unsafe.Pointer(base))
		pp.id = 5
		x := reflect.ValueOf(pp).Pointer()
		q := (*page)(unsafe.Pointer(base + 16))
		q.id = 6
		return fmt.Sprint(x == base, *(*uint64)(unsafe.Pointer(base)), *(*uint64)(unsafe.Pointer(base + 16)), q.id)
	})
	show(14, func() string {
		p := unsafe.Pointer(base)
		q := unsafe.Add(p, 0x80)
		*(*uint32)(q) = 0xCAFE
		b := unsafe.Slice((*byte)(unsafe.Add(p, 0x80)), 4)
		return fmt.Sprint(b, uintptr(q)-base)
	})
	show(15, func() string {
		d := (*[maxMap]byte)(unsafe.Pointer(base))
		b := d[0x1000:0x1004:0x1004]
		copy(b, "4gib")
		return fmt.Sprint(string(d[0x1000:0x1004]), *(*byte)(unsafe.Pointer(base + 0x1001)))
	})
	fmt.Println("done")
}
