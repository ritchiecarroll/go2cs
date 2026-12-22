// ArrayWindowAddress: the address of an array that starts partway into a slice. Go's (*[N]T)(s[k:]) points at s[k], so
// every read, write and number taken through unsafe.Pointer lands there. The conversion's array is a window on the
// slice's whole backing, and its pin answered the backing's first element: the program read and wrote s[0], with no
// panic. Each line also reads the slice, so a write at the wrong element shows in the element it hit.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type Buf [2]int

type Words [2]uint32

type rec struct {
	a int32
	b int32
}

func number(p unsafe.Pointer) uintptr { return uintptr(p) }

// addresses: a read, a number and a store through a window past the slice's start.
func addresses() {
	s := []int{10, 20, 30, 40}
	w := (*[2]int)(s[1:])
	fmt.Println("read", *(*int)(unsafe.Pointer(w)))
	n := uintptr(unsafe.Pointer(w))
	fmt.Println("number", *(*int)(unsafe.Pointer(n)), n == uintptr(unsafe.Pointer(&s[1])), number(unsafe.Pointer(w))-number(unsafe.Pointer(&s[0])))
	*(*int)(unsafe.Pointer(n)) = 99
	fmt.Println("store", s, *w)

	// a window made from an element pointer
	e := (*[2]int)(unsafe.Pointer(&s[2]))
	en := uintptr(unsafe.Pointer(e))
	*(*int)(unsafe.Pointer(en + unsafe.Sizeof(s[0]))) = 44
	fmt.Println("element source", *(*int)(unsafe.Pointer(en)), s)
}

// defined: the same through a defined array type.
func defined() {
	d := []int{1, 2, 3, 4}
	b := (*Buf)(d[2:])
	fmt.Println("defined", *(*int)(unsafe.Pointer(b)), &b[1] == &d[3], &b[0] == &d[0])
	*(*int)(unsafe.Pointer(b)) = 33
	n := uintptr(unsafe.Pointer(b))
	(*(*Buf)(unsafe.Pointer(n)))[1] = 44
	fmt.Println("defined store", d, *b)
}

// windows: two windows over one backing have two numbers, and each resolves to its own window.
func windows() {
	f := []int{10, 20, 30, 40, 50}
	p0 := (*[4]int)(f)
	u0 := uintptr(unsafe.Pointer(p0))
	p1 := (*[4]int)(f[1:])
	u1 := uintptr(unsafe.Pointer(p1))
	fmt.Println("two windows", (*(*[4]int)(unsafe.Pointer(u0)))[0], (*(*[4]int)(unsafe.Pointer(u1)))[0], u1-u0)
	runtime.KeepAlive(p0)
	runtime.KeepAlive(p1)

	// a whole assignment copies into the slice's elements, and the number still names them
	*p1 = [4]int{1, 2, 3, 4}
	fmt.Println("whole", f, *(*int)(unsafe.Pointer(u1)))
}

// views: other element types over a window, whose end is the window's own.
func views() {
	bs := []byte{1, 1, 1, 1, 2, 2, 2, 2}
	bw := (*[4]byte)(bs[4:])
	fmt.Println("pun", *(*uint32)(unsafe.Pointer(bw)))
	*(*uint32)(unsafe.Pointer(bw)) = 0
	*(*byte)(unsafe.Add(unsafe.Pointer(bw), 3)) = 7
	fmt.Println("pun store", bs)

	rs := []rec{{1, 2}, {3, 4}, {5, 6}}
	rw := (*[2]rec)(rs[1:])
	fmt.Println("struct", (*rec)(unsafe.Pointer(rw)).b, *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(rw)) + 4)))

	us := []uint32{1, 2, 3, 4}
	uw := (*Words)(us[2:])
	v := (*[4]uint16)(unsafe.Pointer(uw))
	v[0] = 5
	vs := (*[1 << 20]uint16)(unsafe.Pointer(uw))[:4:4]
	vs[2] = 6
	fmt.Println("view", us, len(vs), cap(vs))
}

// moved: the number holds across a collection.
func moved() {
	big := make([]int, 1000)
	big[600] = 5
	w := (*[4]int)(big[600:])
	n := uintptr(unsafe.Pointer(w))
	for i := 0; i < 3; i++ {
		_ = make([]byte, 1<<20)
		runtime.GC()
	}
	*(*int)(unsafe.Pointer(n)) += 1
	fmt.Println("after a collection", big[600], w[0], big[0])
}

// elements: a pointer to an element of a defined window names the slice's element to unsafe.Slice too.
func elements() {
	us := []uint32{1, 2, 3, 4}
	uw := (*Words)(us[2:])
	unsafe.Slice(&uw[1], 1)[0] = 44
	fmt.Println("slice of an element", us)
}

func main() {
	addresses()
	defined()
	windows()
	views()
	moved()
	elements()
}
