package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type Buf [2]uint32

type node struct{ v int }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func load(p *unsafe.Pointer) string {
	q := (*node)(atomic.LoadPointer(p))
	if q == nil {
		return "nil"
	}
	return fmt.Sprint(q.v)
}

func main() {
	n := &node{42}
	try("elem-elem", func() {
		words := make([]uintptr, 4)
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&words[1])), unsafe.Pointer(n))
		fmt.Println("elem-elem", load((*unsafe.Pointer)(unsafe.Pointer(&words[1]))))
	})
	try("win0-elem", func() {
		words := make([]uintptr, 4)
		w := (*[2]uintptr)(words)
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(w)), unsafe.Pointer(n))
		fmt.Println("win0-elem", load((*unsafe.Pointer)(unsafe.Pointer(&words[0]))))
		fmt.Println("win0-win0", load((*unsafe.Pointer)(unsafe.Pointer(w))))
	})
	try("win1-elem", func() {
		words := make([]uintptr, 4)
		w := (*[2]uintptr)(words[1:])
		atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(w)), unsafe.Pointer(n))
		fmt.Println("win1-win1", load((*unsafe.Pointer)(unsafe.Pointer(w))))
		whole := (*[4]uintptr)(words)
		fmt.Println("win1-whole", load((*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(whole), 8))))
		fmt.Println("win1-elem", load((*unsafe.Pointer)(unsafe.Pointer(&words[1]))))
	})
	runtime.KeepAlive(n)

	us := []uint32{1, 2, 3, 4}
	ub := (*Buf)(us[2:])
	v := (*[8]byte)(unsafe.Pointer(ub))
	try("view", func() { v[4] = 5; fmt.Println("view", us, len(v)) })
	try("view slice", func() {
		vs := (*[1 << 20]uint16)(unsafe.Pointer(ub))[:4:4]
		vs[0] = 7
		fmt.Println("view slice", us, len(vs), cap(vs))
	})

	big := make([]int, 1000)
	big[600] = 5
	bw := (*[4]int)(big[600:])
	num := uintptr(unsafe.Pointer(bw))
	for i := 0; i < 3; i++ {
		_ = make([]byte, 1<<20)
		runtime.GC()
	}
	*(*int)(unsafe.Pointer(num)) += 1
	fmt.Println("after gc", big[600], bw[0], big[0])
}
