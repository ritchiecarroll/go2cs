package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

type Buf [2]uint32

type node struct{ v int }

func main() {
	// unsafe.Slice over an array pointer, at offset 0 and past it
	var a [4]byte
	unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4)[0] = 9
	fmt.Println("slice of &a", a)
	bs := []byte{1, 2, 3, 4}
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs))), 2)[0] = 9
	fmt.Println("slice of window 0", bs)
	unsafe.Slice((*byte)(unsafe.Pointer((*[2]byte)(bs[2:]))), 2)[0] = 9
	fmt.Println("slice of window 2", bs)
	us := []uint32{1, 2, 3, 4}
	ub := (*Buf)(us[2:])
	unsafe.Slice(&ub[1], 1)[0] = 44
	fmt.Println("slice of defined element", us)

	// identity controls
	var arr [3]int
	fmt.Println("plain", unsafe.Pointer(&arr) == unsafe.Pointer(&arr[0]), uintptr(unsafe.Pointer(&arr)) == uintptr(unsafe.Pointer(&arr[0])))

	// a pointer word stored through a window, read through the element, and back
	n := &node{42}
	m := &node{43}
	words := make([]uintptr, 4)
	w := (*[2]uintptr)(words[1:])
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(w)), unsafe.Pointer(n))
	got := (*node)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Pointer(&words[1]))))
	fmt.Println("word", got.v, words[0] == 0, words[1] != 0)
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&words[2])), unsafe.Pointer(m))
	fmt.Println("word back", (*node)(atomic.LoadPointer((*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(w), unsafe.Sizeof(uintptr(0)))))).v)
	runtime.KeepAlive(n)
	runtime.KeepAlive(m)

	// a view of another type over the window, its end the window's own
	v := (*[8]byte)(unsafe.Pointer(ub))
	v[4] = 5
	fmt.Println("view", us, len(v))
	vs := (*[1 << 20]uint16)(unsafe.Pointer(ub))[:4:4]
	vs[0] = 7
	fmt.Println("view slice", us, len(vs), cap(vs))

	// the number survives a collection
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
