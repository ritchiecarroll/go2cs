package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
	"unsafe"
)

type rec struct {
	id   uint32
	kind uint16
	_    uint16
	n    int64
}

func main() {
	mem, err := syscall.Mmap(-1, 0, 8192, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(mem), cap(mem), mem[0])
	words := unsafe.Slice((*uint32)(unsafe.Pointer(&mem[0])), 16)
	for i := range words {
		words[i] = uint32(i*i) | 1<<24
	}
	fmt.Println(mem[:12], binary.LittleEndian.Uint32(mem[60:]))
	recs := unsafe.Slice((*rec)(unsafe.Pointer(&mem[256])), 4)
	for i := range recs {
		recs[i] = rec{uint32(9 - i), uint16(i), 0, int64(i) << 33}
	}
	slices.SortFunc(recs, func(a, b rec) int { return int(a.id) - int(b.id) })
	fmt.Println(recs, mem[256], mem[272])
	p := &recs[2]
	p.n++
	q := (*rec)(unsafe.Pointer(&mem[256+32]))
	fmt.Println(p == q, q.n, uintptr(unsafe.Pointer(p))-uintptr(unsafe.Pointer(&mem[0])))
	c := (*int64)(unsafe.Pointer(&mem[1024]))
	done := make(chan bool)
	for range 4 {
		go func() {
			for range 1000 {
				atomic.AddInt64(c, 3)
			}
			done <- true
		}()
	}
	for range 4 {
		<-done
	}
	runtime.GC()
	fmt.Println(*c, binary.LittleEndian.Uint64(mem[1024:]))
	page := (*[4096]byte)(mem[4096:])
	copy(page[:], "second page")
	fmt.Println(string(mem[4096:4107]), len(page), &page[1] == &mem[4097])
	grown := append(mem[8190:8192:8192], 7, 8)
	grown[0] = 5
	fmt.Println(grown, mem[8190], cap(mem[8190:]))
	part := append(mem[100:102], 42)
	fmt.Println(part, mem[102])
	fmt.Println(bytes.Count(mem, []byte{1}), bytes.IndexByte(mem, 's'))
	m := map[*rec]string{p: "p"}
	fmt.Println(m[q], m[&recs[2]], len(m))
	s := unsafe.String(&mem[4096], 6)
	t := string(mem[4096:4102])
	mem[4096] = 'S'
	fmt.Println(s, t)
	fmt.Println(syscall.Munmap(mem))
}
